package probe

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/kaherro/MultiPing/internal/config"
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

func (c *Client) heartbeatRequest(ctx context.Context) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/agent/heartbeat", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	return req, nil
}

func (c *Client) Heartbeat(ctx context.Context) error {
	req, err := c.heartbeatRequest(ctx)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("heartbeat: HTTP %d", resp.StatusCode)
	}
	return nil
}
