
package countries

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const CountriesURL = "https://orbit-gate-access-vault.lovable.app/api/vpn/countries"

type Country struct {
	Name      string `json:"name"`
	Code      string `json:"code"`
	ISO       string `json:"iso"`
	Flag      string `json:"flag"`
	FlagEmoji string `json:"flag_emoji"`
}

type APIResponse struct {
	Countries []Country `json:"countries"`
	Data      []Country `json:"data"`
}

type Client struct {
	HTTPClient *http.Client
}

func NewClient() *Client {
	return &Client{
		HTTPClient: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

// Fetch retrieves the available VPN countries.
func (c *Client) Fetch(ctx context.Context) ([]Country, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		CountriesURL,
		nil,
	)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Accept", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("countries API request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return nil, err
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf(
			"countries API returned HTTP %s: %s",
			resp.Status,
			strings.TrimSpace(string(body)),
		)
	}

	var result APIResponse

	if err := json.Unmarshal(body, &result); err != nil {
		// Also support APIs returning a direct JSON array.
		var countries []Country
		if arrayErr := json.Unmarshal(body, &countries); arrayErr != nil {
			return nil, fmt.Errorf("decode countries response: %w", err)
		}
		return normalize(countries), nil
	}

	if result.Countries != nil {
		return normalize(result.Countries), nil
	}

	if result.Data != nil {
		return normalize(result.Data), nil
	}

	return []Country{}, nil
}

func normalize(items []Country) []Country {
	for i := range items {
		if items[i].Code == "" {
			items[i].Code = items[i].ISO
		}

		if items[i].Flag == "" {
			items[i].Flag = items[i].FlagEmoji
		}
	}
	return items
}

// GetCountries retrieves countries using the default client.
func GetCountries(ctx context.Context) ([]Country, error) {
	return NewClient().Fetch(ctx)
}
