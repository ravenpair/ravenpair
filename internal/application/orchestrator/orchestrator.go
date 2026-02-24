package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/internal/ports"
	"github.com/ravenpair/ravenpair/pkg/uid"
)

// Orchestrator subscribes to task events and drives the Huginn/Muninn loop.
type Orchestrator struct {
	taskRepo    domain.TaskRepository
	agentRepo   domain.AgentRepository
	runRepo     domain.RunRepository
	memRepo     domain.MemoryRepository
	eventBus    ports.EventBus
	llm         ports.LLMClient
	executor    ports.ToolExecutor
	registry    ports.PluginRegistry
	embedModel  string
	chatModel   string
}

type Config struct {
	TaskRepo   domain.TaskRepository
	AgentRepo  domain.AgentRepository
	RunRepo    domain.RunRepository
	MemRepo    domain.MemoryRepository
	EventBus   ports.EventBus
	LLM        ports.LLMClient
	Executor   ports.ToolExecutor
	Registry   ports.PluginRegistry
	EmbedModel string
	ChatModel  string
}

func New(cfg Config) *Orchestrator {
	return &Orchestrator{
		taskRepo:   cfg.TaskRepo,
		agentRepo:  cfg.AgentRepo,
		runRepo:    cfg.RunRepo,
		memRepo:    cfg.MemRepo,
		eventBus:   cfg.EventBus,
		llm:        cfg.LLM,
		executor:   cfg.Executor,
		registry:   cfg.Registry,
		embedModel: cfg.EmbedModel,
		chatModel:  cfg.ChatModel,
	}
}

// Start subscribes to task.submitted events and begins processing.
func (o *Orchestrator) Start(ctx context.Context) error {
	return o.eventBus.Subscribe(ctx, ports.TopicTaskSubmitted, o.handleTaskSubmitted)
}

func (o *Orchestrator) handleTaskSubmitted(ctx context.Context, msg ports.EventBusMessage) error {
	var payload struct {
		TaskID      string `json:"task_id"`
		WorkspaceID string `json:"workspace_id"`
	}
	if err := json.Unmarshal(msg.Payload, &payload); err != nil {
		return fmt.Errorf("unmarshaling task.submitted payload: %w", err)
	}

	go func() {
		if err := o.runTask(context.Background(), payload.TaskID, payload.WorkspaceID); err != nil {
			log.Error().Err(err).Str("task_id", payload.TaskID).Msg("task execution failed")
		}
	}()
	return nil
}

func (o *Orchestrator) runTask(ctx context.Context, taskID, workspaceID string) error {
	task, err := o.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return fmt.Errorf("getting task: %w", err)
	}

	// Get Huginn and Muninn agents for this workspace
	huginnAgent, err := o.agentRepo.GetByWorkspaceAndRole(ctx, workspaceID, domain.AgentRoleHuginn)
	if err != nil {
		return fmt.Errorf("getting huginn agent: %w", err)
	}
	muninnAgent, err := o.agentRepo.GetByWorkspaceAndRole(ctx, workspaceID, domain.AgentRoleMuninn)
	if err != nil {
		return fmt.Errorf("getting muninn agent: %w", err)
	}

	// Create Run
	now := time.Now()
	run := &domain.Run{
		ID:        uid.New(),
		TaskID:    task.ID,
		HuginnID:  huginnAgent.ID,
		MuninnID:  muninnAgent.ID,
		Status:    domain.RunStatusStarted,
		StartedAt: now,
		CreatedAt: now,
	}
	if err := o.runRepo.Create(ctx, run); err != nil {
		return fmt.Errorf("creating run: %w", err)
	}

	o.publishEvent(ctx, ports.TopicRunStarted, map[string]string{"run_id": run.ID, "task_id": task.ID})

	// Update task to running
	task.TransitionTo(domain.TaskStatusRunning)
	_ = o.taskRepo.Update(ctx, task)

	huginn := newHuginn(huginnAgent, o.llm, o.executor, o.registry)
	muninn := newMuninn(muninnAgent, o.memRepo, o.llm, o.embedModel)

	// Main loop
	messages := []ports.Message{
		{Role: "user", Content: task.Description},
	}

	run.Status = domain.RunStatusRunning
	_ = o.runRepo.Update(ctx, run)

	var finalAnswer string
	for stepIdx := 0; stepIdx < maxSteps; stepIdx++ {
		stepStart := time.Now()

		// Muninn: retrieve relevant context
		context_, err := muninn.RetrieveContext(ctx, workspaceID, lastUserContent(messages), 5)
		if err != nil {
			log.Warn().Err(err).Msg("muninn retrieval failed")
		}
		if context_ != "" {
			// Inject context as a system message before the latest user message
			messages = injectContext(messages, context_)
		}

		// Huginn: plan next step
		resp, err := huginn.PlanStep(ctx, workspaceID, messages)
		if err != nil {
			return o.failRun(ctx, run, task, fmt.Sprintf("huginn plan step failed: %v", err))
		}

		durationMs := time.Since(stepStart).Milliseconds()

		// Record the step
		step := &domain.RunStep{
			ID:          uid.New(),
			RunID:       run.ID,
			StepIndex:   stepIdx,
			AgentRole:   domain.AgentRoleHuginn,
			Instruction: lastUserContent(messages),
			Result:      resp.Content,
			DurationMs:  durationMs,
			CreatedAt:   time.Now(),
		}

		// Handle tool calls
		if len(resp.ToolCalls) > 0 {
			// Add assistant message with tool calls
			messages = append(messages, ports.Message{
				Role:      "assistant",
				Content:   resp.Content,
				ToolCalls: resp.ToolCalls,
			})

			for _, tc := range resp.ToolCalls {
				result, err := huginn.ExecuteToolCall(ctx, tc)
				var resultStr string
				if err != nil {
					resultStr = fmt.Sprintf("error: %v", err)
				} else {
					resultStr = string(result)
				}
				messages = append(messages, ports.Message{
					Role:       "tool",
					Content:    resultStr,
					ToolCallID: tc.ID,
				})
			}
			step.Result = "tool calls executed"
		} else {
			// No tool calls: this is the final answer
			finalAnswer = resp.Content
			messages = append(messages, ports.Message{Role: "assistant", Content: resp.Content})
			_ = o.runRepo.CreateStep(ctx, step)
			o.publishEvent(ctx, ports.TopicRunStepCompleted, map[string]any{
				"run_id": run.ID, "step_index": stepIdx, "result": resp.Content,
			})
			break
		}

		_ = o.runRepo.CreateStep(ctx, step)
		o.publishEvent(ctx, ports.TopicRunStepCompleted, map[string]any{
			"run_id": run.ID, "step_index": stepIdx,
		})
	}

	// Muninn: write back the final answer as a new memory
	if finalAnswer != "" {
		_ = muninn.WriteBack(ctx, workspaceID, &task.ID, finalAnswer)
	}

	// Complete the run
	completedAt := time.Now()
	run.Status = domain.RunStatusCompleted
	run.CompletedAt = &completedAt
	_ = o.runRepo.Update(ctx, run)

	task.TransitionTo(domain.TaskStatusCompleted)
	_ = o.taskRepo.Update(ctx, task)

	o.publishEvent(ctx, ports.TopicRunCompleted, map[string]string{"run_id": run.ID, "task_id": task.ID})
	return nil
}

func (o *Orchestrator) failRun(ctx context.Context, run *domain.Run, task *domain.Task, reason string) error {
	run.Status = domain.RunStatusFailed
	now := time.Now()
	run.CompletedAt = &now
	_ = o.runRepo.Update(ctx, run)

	task.TransitionTo(domain.TaskStatusFailed)
	_ = o.taskRepo.Update(ctx, task)

	o.publishEvent(ctx, ports.TopicRunFailed, map[string]string{
		"run_id": run.ID, "task_id": task.ID, "reason": reason,
	})
	return fmt.Errorf(reason)
}

func (o *Orchestrator) publishEvent(ctx context.Context, topic string, payload any) {
	data, _ := json.Marshal(payload)
	if err := o.eventBus.Publish(ctx, topic, data); err != nil {
		log.Warn().Err(err).Str("topic", topic).Msg("failed to publish event")
	}
}

func lastUserContent(messages []ports.Message) string {
	for i := len(messages) - 1; i >= 0; i-- {
		if messages[i].Role == "user" {
			return messages[i].Content
		}
	}
	return ""
}

func injectContext(messages []ports.Message, context_ string) []ports.Message {
	// Insert a system message at index 1 (after any existing system message at 0)
	result := make([]ports.Message, 0, len(messages)+1)
	for i, m := range messages {
		if i == 1 || (i == 0 && m.Role != "system") {
			result = append(result, ports.Message{
				Role:    "system",
				Content: context_,
			})
		}
		result = append(result, m)
	}
	return result
}
