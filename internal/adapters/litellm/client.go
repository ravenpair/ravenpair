package litellm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/ravenpair/ravenpair/internal/ports"
	"github.com/ravenpair/ravenpair/pkg/errs"
)

// Client implements ports.LLMClient against a LiteLLM proxy.
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		baseURL:    baseURL,
		apiKey:     apiKey,
		httpClient: &http.Client{},
	}
}

func (c *Client) Chat(ctx context.Context, model string, messages []ports.Message, tools []map[string]any, stream bool) (<-chan string, error) {
	req := chatRequest{
		Model:    model,
		Messages: convertMessages(messages),
		Tools:    tools,
		Stream:   stream,
	}

	body, err := c.post(ctx, "/chat/completions", req)
	if err != nil {
		return nil, err
	}

	ch := make(chan string, 64)
	go parseSSEStream(ctx, body, ch)
	return ch, nil
}

func (c *Client) ChatSync(ctx context.Context, model string, messages []ports.Message, tools []map[string]any) (*ports.LLMResponse, error) {
	req := chatRequest{
		Model:    model,
		Messages: convertMessages(messages),
		Tools:    tools,
		Stream:   false,
	}

	body, err := c.post(ctx, "/chat/completions", req)
	if err != nil {
		return nil, err
	}
	defer body.Close()

	var resp chatResponse
	if err := json.NewDecoder(body).Decode(&resp); err != nil {
		return nil, errs.Internal("decoding chat response", err)
	}

	if len(resp.Choices) == 0 {
		return &ports.LLMResponse{}, nil
	}

	result := &ports.LLMResponse{
		Content: resp.Choices[0].Message.Content,
	}
	for _, tc := range resp.Choices[0].Message.ToolCalls {
		result.ToolCalls = append(result.ToolCalls, ports.ToolCall{
			ID:   tc.ID,
			Type: tc.Type,
			Function: struct {
				Name      string `json:"name"`
				Arguments string `json:"arguments"`
			}{Name: tc.Function.Name, Arguments: tc.Function.Arguments},
		})
	}
	return result, nil
}

func (c *Client) Embed(ctx context.Context, model string, texts []string) ([][]float32, error) {
	req := embedRequest{Model: model, Input: texts}

	body, err := c.post(ctx, "/embeddings", req)
	if err != nil {
		return nil, err
	}
	defer body.Close()

	var resp embedResponse
	if err := json.NewDecoder(body).Decode(&resp); err != nil {
		return nil, errs.Internal("decoding embed response", err)
	}

	embeddings := make([][]float32, len(resp.Data))
	for i, d := range resp.Data {
		embeddings[i] = d.Embedding
	}
	return embeddings, nil
}

func (c *Client) post(ctx context.Context, path string, payload any) (io.ReadCloser, error) {
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, errs.Internal("marshaling request", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(data))
	if err != nil {
		return nil, errs.Internal("building http request", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, errs.Internal("http request", err)
	}
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return nil, errs.Internal(fmt.Sprintf("litellm %d: %s", resp.StatusCode, string(b)), nil)
	}
	return resp.Body, nil
}

func convertMessages(msgs []ports.Message) []chatMessage {
	out := make([]chatMessage, len(msgs))
	for i, m := range msgs {
		cm := chatMessage{
			Role:       m.Role,
			Content:    m.Content,
			ToolCallID: m.ToolCallID,
		}
		for _, tc := range m.ToolCalls {
			cm.ToolCalls = append(cm.ToolCalls, toolCall{
				ID:   tc.ID,
				Type: tc.Type,
				Function: toolFunction{
					Name:      tc.Function.Name,
					Arguments: tc.Function.Arguments,
				},
			})
		}
		out[i] = cm
	}
	return out
}
