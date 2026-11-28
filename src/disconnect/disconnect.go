
package disconnect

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

const disconnectURL = "https://orbit-gate-access-vault.lovable.app/api/vpn/disconnect"

func NewDisconnectCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "disconnect",
		Short:   "Disconnect from VPN",
		Long:    "Disconnect your active VPN connection.",
		Aliases: []string{"down", "stop"},
		RunE: func(cmd *cobra.Command, args []string) error {
			return Disconnect(cmd.Context(), cmd.OutOrStdout())
		},
	}
}

func Disconnect(ctx context.Context, output io.Writer) error {
	token, err := auth.LoadToken()
	if err != nil {
		return fmt.Errorf(
			"login required\nRun: vpn-tool auth login --scope openid,email",
		)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		disconnectURL,
		nil,
	)
	if err != nil {
		return fmt.Errorf("create disconnect request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("VPN disconnect request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	if err != nil {
		return fmt.Errorf("read disconnect response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf(
			"VPN disconnect failed: HTTP %s: %s",
			resp.Status,
			strings.TrimSpace(string(body)),
		)
	}

	fmt.Fprintln(output, "VPN disconnected successfully!")

	if len(strings.TrimSpace(string(body))) > 0 {
		var result map[string]interface{}

		if json.Unmarshal(body, &result) == nil {
			formatted, err := json.MarshalIndent(result, "", "  ")
			if err == nil {
				fmt.Fprintln(output, string(formatted))
				return nil
			}
		}

		fmt.Fprintln(output, strings.TrimSpace(string(body)))
	}

	return nil
}
