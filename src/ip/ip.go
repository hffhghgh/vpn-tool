
package ip

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"vpn-tool/src/auth"
)

const (
	ipAPIURL = "https://orbit-gate-access-vault.lovable.app/api/vpn/ip"
)

type GenerateIPRequest struct {
	CountryCode string `json:"countryCode"`
	Count       int    `json:"count"`
}

func NewIPCmd() *cobra.Command {
	var (
		country string
		count   int
	)

	cmd := &cobra.Command{
		Use:   "ip",
		Short: "Generate VPN IP pool",
		Long:  "Generate a pool of VPN IP addresses using the Orbit Gate API.",
		Example: `vpn-tool ip
vpn-tool ip --country US
vpn-tool ip --country US --count 5
vpn-tool ip --country GB --count 10`,
		RunE: func(cmd *cobra.Command, args []string) error {
			country = strings.ToUpper(strings.TrimSpace(country))

			if len(country) != 2 {
				return fmt.Errorf("country must be a two-letter country code")
			}

			if count < 1 || count > 100 {
				return fmt.Errorf("count must be between 1 and 100")
			}

			return generateIPPool(
				cmd.Context(),
				cmd.OutOrStdout(),
				country,
				count,
			)
		},
	}

	cmd.Flags().StringVar(
		&country,
		"country",
		"US",
		"Country code (US, GB, DE, FR)",
	)

	cmd.Flags().IntVar(
		&count,
		"count",
		5,
		"Number of IP addresses to generate",
	)

	return cmd
}

func generateIPPool(
	ctx context.Context,
	output io.Writer,
	country string,
	count int,
) error {
	// Load saved OAuth access token.
	token, err := auth.LoadToken()
	if err != nil {
		return fmt.Errorf(
			"authentication required: run vpn-tool auth login",
		)
	}

	payload := GenerateIPRequest{
		CountryCode: country,
		Count:       count,
	}

	jsonData, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("encode request: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		ipAPIURL,
		bytes.NewReader(jsonData),
	)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("IP generation request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return fmt.Errorf("read API response: %w", err)
	}

	if resp.StatusCode == http.StatusUnauthorized ||
		resp.StatusCode == http.StatusForbidden {
		return fmt.Errorf(
			"authentication rejected: run vpn-tool auth login",
		)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf(
			"IP generation failed: HTTP %s: %s",
			resp.Status,
			strings.TrimSpace(string(body)),
		)
	}

	// Pretty-print the API response.
	var pretty bytes.Buffer

	if err := json.Indent(&pretty, body, "", "  "); err != nil {
		return fmt.Errorf("invalid API JSON response: %w", err)
	}

	fmt.Fprintln(output, "========== VPN IP POOL ==========")
	fmt.Fprintf(output, "Country: %s\n", country)
	fmt.Fprintf(output, "Requested count: %d\n", count)
	fmt.Fprintln(output, "Status: Success")
	fmt.Fprintln(output)
	fmt.Fprintln(output, pretty.String())

	return nil
}
