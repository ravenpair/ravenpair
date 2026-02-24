package pluginrunner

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

// Runner implements ports.ToolExecutor by calling plugin HTTP endpoints.
type Runner struct {
	registry   ports.PluginRegistry
	httpClient *http.Client
}

func NewRunner(registry ports.PluginRegistry) *Runner {
	return &Runner{
		registry:   registry,
		httpClient: &http.Client{},
	}
}

func (r *Runner) Execute(ctx context.Context, pluginName, toolName string, input json.RawMessage) (json.RawMessage, error) {
	plugin, err := r.registry.Get(ctx, pluginName)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/plugin/tools/%s", plugin.BaseURL, toolName)
	reqBody, err := json.Marshal(map[string]any{"input": input})
	if err != nil {
		return nil, errs.Internal("marshaling tool input", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(reqBody))
	if err != nil {
		return nil, errs.Internal("building plugin request", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if plugin.AuthToken != nil {
		req.Header.Set("X-Plugin-Token", *plugin.AuthToken)
	}

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, errs.Internal(fmt.Sprintf("calling plugin %s tool %s", pluginName, toolName), err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return nil, errs.Internal(fmt.Sprintf("plugin %s/%s returned %d: %s", pluginName, toolName, resp.StatusCode, b), nil)
	}

	var result struct {
		Output json.RawMessage `json:"output"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, errs.Internal("decoding plugin response", err)
	}
	return result.Output, nil
}
