
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

const whoamiURL = "https://orbit-gate-access-vault.lovable.app/api/whoami"

func NewStatusCmd() *cobra.Command {
	var showToken bool

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show authentication status",
		Long:  "Check your saved VPN Tool authentication against the Orbit Gate API.",
		Example: `vpn-tool auth status
vpn-tool auth status --show-token`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()

			// Load saved access token.
			token, err := LoadToken()
			if err != nil {
				fmt.Fprintln(cmd.OutOrStdout(), "Status: Not authenticated")
				return fmt.Errorf("please login: vpn-tool auth login")
			}

			// Display token only when explicitly requested.
			if showToken {
				fmt.Fprintf(cmd.OutOrStdout(), "Access Token: %s\n", token)
			}

			fmt.Fprintln(cmd.OutOrStdout(), "Checking authentication...")

			// Request authenticated user information.
			req, err := http.NewRequestWithContext(
				ctx,
				http.MethodGet,
				whoamiURL,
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
				return fmt.Errorf("whoami request failed: %w", err)
			}
			defer resp.Body.Close()

			body, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
			if err != nil {
				return fmt.Errorf("read API response: %w", err)
			}

			if resp.StatusCode == http.StatusUnauthorized ||
				resp.StatusCode == http.StatusForbidden {
				fmt.Fprintln(cmd.OutOrStdout(), "Status: Not authenticated")
				return errors.New("API rejected the access token; run vpn-tool auth login")
			}

			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				return fmt.Errorf(
					"whoami API returned HTTP %s: %s",
					resp.Status,
					strings.TrimSpace(string(body)),
				)
			}

			// Parse and format user information.
			var user json.RawMessage
			if err := json.Unmarshal(body, &user); err != nil {
				return fmt.Errorf("invalid whoami JSON response: %w", err)
			}

			var pretty strings.Builder
			if err := json.Indent(&pretty, user, "", "  "); err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout())
			fmt.Fprintln(cmd.OutOrStdout(), "========== VPN TOOL AUTH ==========")
			fmt.Fprintln(cmd.OutOrStdout(), "Status: Authenticated")
			fmt.Fprintln(cmd.OutOrStdout(), "API: Orbit Gate")
			fmt.Fprintln(cmd.OutOrStdout())
			fmt.Fprintln(cmd.OutOrStdout(), "User Information:")
			fmt.Fprintln(cmd.OutOrStdout(), pretty.String())
			fmt.Fprintln(cmd.OutOrStdout())
			fmt.Fprintln(cmd.OutOrStdout(), "Authentication verified!")

			return nil
		},
	}

	cmd.Flags().BoolVar(
		&showToken,
		"show-token",
		false,
		"Display the saved access token",
	)

	return cmd
}

// LoadStoredAuth loads the complete saved authentication file.
func LoadStoredAuth() (*StoredAuth, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}

	path := configDir + "/vpn-tool/auth.json"

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var stored StoredAuth
	if err := json.Unmarshal(data, &stored); err != nil {
		return nil, err
	}

	if stored.AccessToken == "" {
		return nil, errors.New("no access token found")
	}

	return &stored, nil
}
