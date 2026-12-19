package probe

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/kaherro/MultiPing/internal/config"
	"github.com/kaherro/MultiPing/internal/domain"
)

type Client struct {
	baseURL, token string
	httpClient     *http.Client
}

func NewClient(cfg config.ProbeConfig) *Client {
	return &Client{baseURL: cfg.CoordinatorURL, token: cfg.AgentToken, httpClient: &http.Client{
		Timeout:       10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (c *Client) post(ctx context.Context, path string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/agent/"+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	return c.httpClient.Do(req)
}

func (c *Client) Heartbeat(ctx context.Context) error {
	resp, err := c.post(ctx, "heartbeat")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("heartbeat: HTTP %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) ClaimJobs(ctx context.Context) ([]domain.Job, error) {
	resp, err := c.post(ctx, "jobs/claim")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("claim jobs: HTTP %d", resp.StatusCode)
	}
	var jobs []domain.Job
	if err := json.NewDecoder(resp.Body).Decode(&jobs); err != nil {
		return nil, fmt.Errorf("decode jobs: %w", err)
	}
	if jobs == nil {
		return nil, fmt.Errorf("claim jobs: expected an array")
	}
	return jobs, nil
}
