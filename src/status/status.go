
package status

import (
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

const statusURL = "https://orbit-gate-access-vault.lovable.app/api/vpn/status"

func NewStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show current VPN connection status",
		Long:  "Retrieve the current VPN connection status from Orbit Gate.",
		Example: `vpn-tool status`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return getVPNStatus(cmd.Context(), cmd.OutOrStdout())
		},
	}
}

func getVPNStatus(ctx context.Context, output io.Writer) error {
	// Load saved authentication token.
	token, err := auth.LoadToken()
	if err != nil {
		return fmt.Errorf(
			"login required: run vpn-tool auth login --scope openid,email",
		)
	}

	// Create authenticated API request.
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		statusURL,
		nil,
	)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	client := &http.Client{
		Timeout: 20 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("VPN status request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	if err != nil {
		return fmt.Errorf("read VPN status response: %w", err)
	}

	if resp.StatusCode == http.StatusUnauthorized ||
		resp.StatusCode == http.StatusForbidden {
		return fmt.Errorf("authentication failed: run vpn-tool auth login")
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf(
			"VPN status API returned HTTP %s: %s",
			resp.Status,
			strings.TrimSpace(string(body)),
		)
	}

	// Pretty-print JSON response.
	var result json.RawMessage

	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("invalid VPN status response: %w", err)
	}

	var pretty strings.Builder

	if err := json.Indent(&pretty, result, "", "  "); err != nil {
		return err
	}

	fmt.Fprintln(output, "========== VPN STATUS ==========")
	fmt.Fprintln(output, pretty.String())

	return nil
}
