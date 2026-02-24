package domain_test

import (
	"testing"

	"github.com/ravenpair/ravenpair/internal/domain"
)

func TestTaskStatusTransitions_ValidPaths(t *testing.T) {
	tests := []struct {
		from domain.TaskStatus
		to   domain.TaskStatus
	}{
		{domain.TaskStatusPending, domain.TaskStatusQueued},
		{domain.TaskStatusPending, domain.TaskStatusCancelled},
		{domain.TaskStatusQueued, domain.TaskStatusRunning},
		{domain.TaskStatusQueued, domain.TaskStatusCancelled},
		{domain.TaskStatusRunning, domain.TaskStatusCompleted},
		{domain.TaskStatusRunning, domain.TaskStatusFailed},
		{domain.TaskStatusRunning, domain.TaskStatusCancelled},
		{domain.TaskStatusFailed, domain.TaskStatusQueued},
	}

	for _, tt := range tests {
		t.Run(string(tt.from)+"->"+string(tt.to), func(t *testing.T) {
			task := &domain.Task{Status: tt.from}
			if !task.CanTransitionTo(tt.to) {
				t.Errorf("expected transition %s -> %s to be allowed", tt.from, tt.to)
			}
			if !task.TransitionTo(tt.to) {
				t.Errorf("TransitionTo returned false for valid transition %s -> %s", tt.from, tt.to)
			}
			if task.Status != tt.to {
				t.Errorf("expected status %s after transition, got %s", tt.to, task.Status)
			}
		})
	}
}

func TestTaskStatusTransitions_InvalidPaths(t *testing.T) {
	tests := []struct {
		from domain.TaskStatus
		to   domain.TaskStatus
	}{
		{domain.TaskStatusPending, domain.TaskStatusRunning},
		{domain.TaskStatusPending, domain.TaskStatusCompleted},
		{domain.TaskStatusCompleted, domain.TaskStatusQueued},
		{domain.TaskStatusCompleted, domain.TaskStatusPending},
		{domain.TaskStatusCancelled, domain.TaskStatusQueued},
		{domain.TaskStatusCancelled, domain.TaskStatusRunning},
		{domain.TaskStatusRunning, domain.TaskStatusPending},
		{domain.TaskStatusRunning, domain.TaskStatusQueued},
	}

	for _, tt := range tests {
		t.Run(string(tt.from)+"->"+string(tt.to), func(t *testing.T) {
			task := &domain.Task{Status: tt.from}
			if task.CanTransitionTo(tt.to) {
				t.Errorf("expected transition %s -> %s to be forbidden", tt.from, tt.to)
			}
			if task.TransitionTo(tt.to) {
				t.Errorf("TransitionTo returned true for invalid transition %s -> %s", tt.from, tt.to)
			}
			if task.Status != tt.from {
				t.Errorf("status changed despite invalid transition: expected %s, got %s", tt.from, task.Status)
			}
		})
	}
}

func TestTaskTransitionUpdatesTime(t *testing.T) {
	task := &domain.Task{Status: domain.TaskStatusPending}
	before := task.UpdatedAt
	task.TransitionTo(domain.TaskStatusQueued)
	if !task.UpdatedAt.After(before) {
		t.Error("expected UpdatedAt to be updated after transition")
	}
}

func TestTaskPriorityValues(t *testing.T) {
	if domain.TaskPriorityLow >= domain.TaskPriorityNormal {
		t.Error("low priority should be less than normal")
	}
	if domain.TaskPriorityNormal >= domain.TaskPriorityHigh {
		t.Error("normal priority should be less than high")
	}
}
