package pluginrunner

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/ravenpair/ravenpair/internal/domain"
	"github.com/ravenpair/ravenpair/pkg/errs"
)

// Registry implements ports.PluginRegistry backed by a PluginRepository
// and HTTP manifest fetching.
type Registry struct {
	repo       domain.PluginRepository
	httpClient *http.Client
}

func NewRegistry(repo domain.PluginRepository) *Registry {
	return &Registry{
		repo:       repo,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (r *Registry) Register(ctx context.Context, p *domain.Plugin) error {
	// Fetch manifest first
	if err := r.fetchAndApplyManifest(ctx, p); err != nil {
		log.Warn().Err(err).Str("plugin", p.Name).Msg("could not fetch plugin manifest on registration")
	}
	return r.repo.Create(ctx, p)
}

func (r *Registry) Get(ctx context.Context, name string) (*domain.Plugin, error) {
	return r.repo.GetByName(ctx, name)
}

func (r *Registry) ListEnabled(ctx context.Context, workspaceID string) ([]*domain.Plugin, error) {
	return r.repo.ListEnabled(ctx, workspaceID)
}

func (r *Registry) SyncManifest(ctx context.Context, pluginID string) error {
	p, err := r.repo.GetByID(ctx, pluginID)
	if err != nil {
		return err
	}
	if err := r.fetchAndApplyManifest(ctx, p); err != nil {
		return err
	}
	p.UpdatedAt = time.Now()
	return r.repo.Update(ctx, p)
}

// pluginManifest is the JSON shape returned by GET /plugin/manifest.
type pluginManifest struct {
	Name        string                   `json:"name"`
	Version     string                   `json:"version"`
	Description string                   `json:"description"`
	Tools       []domain.ToolDefinition  `json:"tools"`
}

func (r *Registry) fetchAndApplyManifest(ctx context.Context, p *domain.Plugin) error {
	url := p.BaseURL + "/plugin/manifest"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return errs.Internal("building manifest request", err)
	}
	if p.AuthToken != nil {
		req.Header.Set("X-Plugin-Token", *p.AuthToken)
	}

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return errs.Internal(fmt.Sprintf("fetching manifest from %s", url), err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(resp.Body)
		return errs.Internal(fmt.Sprintf("manifest endpoint returned %d: %s", resp.StatusCode, b), nil)
	}

	var manifest pluginManifest
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return errs.Internal("reading manifest body", err)
	}
	if err := json.NewDecoder(bytes.NewReader(body)).Decode(&manifest); err != nil {
		return errs.Internal("decoding manifest", err)
	}

	if manifest.Version != "" {
		p.Version = manifest.Version
	}
	if len(manifest.Tools) > 0 {
		p.Tools = manifest.Tools
	}
	return nil
}
