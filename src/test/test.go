
package test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"vpn-tool/src/auth"
)

const TestURL = "https://orbit-gate-access-vault.lovable.app/api/vpn/test"

type TestRequest struct {
	MS int `json:"ms"`
}

type TestResponse map[string]any

type Client struct {
	HTTPClient *http.Client
}

func NewClient() *Client {
	return &Client{
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) Run(ctx context.Context, ms int) (TestResponse, error) {
	if ms < 0 {
		return nil, fmt.Errorf("ms cannot be negative")
	}

	token, err := auth.LoadToken()
	if err != nil {
		return nil, fmt.Errorf("authentication required: %w", err)
	}

	payload, err := json.Marshal(TestRequest{MS: ms})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		TestURL,
		bytes.NewReader(payload),
	)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("VPN test request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf(
			"API returned HTTP %d: %s",
			resp.StatusCode,
			string(body),
		)
	}

	var result TestResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("invalid API JSON response: %w", err)
	}

	return result, nil
}
