package probe

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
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

func (c *Client) post(ctx context.Context, path string, body io.Reader) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/agent/"+path, body)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	return c.httpClient.Do(req)
}

func (c *Client) Heartbeat(ctx context.Context) error {
	resp, err := c.post(ctx, "heartbeat", nil)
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
	resp, err := c.post(ctx, "jobs/claim", nil)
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

func (c *Client) SubmitResult(ctx context.Context, jobID int64, check domain.CheckResult) error {
	result := domain.JobResult{OK: &check.OK, HTTPCode: check.HTTPCode, LatencyMS: &check.LatencyMS, CheckedAt: check.CheckedAT}
	if check.Error != nil {
		result.Error = check.Error.Error()
	}
	body, err := json.Marshal(result)
	if err != nil {
		return err
	}
	path := fmt.Sprintf("jobs/%d/result", jobID)
	for attempt := 0; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		retry, err := c.sendResult(ctx, path, body)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !retry || attempt == 3 {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second << attempt):
		}
	}
}

func (c *Client) sendResult(ctx context.Context, path string, body []byte) (bool, error) {
	resp, err := c.post(ctx, path, bytes.NewReader(body))
	if err != nil {
		return true, err
	}
	defer resp.Body.Close()
	code := resp.StatusCode
	if code == http.StatusNoContent {
		return false, nil
	}
	retry := code == http.StatusRequestTimeout || code == http.StatusTooManyRequests || (code >= 500 && code <= 599)
	return retry, fmt.Errorf("submit result: HTTP %d", code)
}
