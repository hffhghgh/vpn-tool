
package connect

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"

	"vpn-tool/src/auth"
)

const connectURL = "https://orbit-gate-access-vault.lovable.app/api/vpn/connect"

type ConnectRequest struct {
	CountryCode string `json:"countryCode"`
}

func NewConnectCmd() *cobra.Command {
	var country string

	cmd := &cobra.Command{
		Use:   "connect",
		Short: "Connect to a VPN server",
		Long:  "Connect to a VPN server using the Orbit Gate API.",
		Example: `vpn-tool connect
vpn-tool connect --country US
vpn-tool connect --country GB
vpn-tool connect --country DE`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()

			// Load saved access token.
			token, err := auth.LoadToken()
			if err != nil {
				return fmt.Errorf(
					"login required\nRun: vpn-tool auth login --scope openid,email",
				)
			}

			// Prompt for country if not supplied.
			if strings.TrimSpace(country) == "" {
				prompt := &survey.Input{
					Message: "Enter VPN country code (US, GB, DE):",
					Default: "US",
				}

				if err := survey.AskOne(
					prompt,
					&country,
					survey.WithValidator(survey.Required),
				); err != nil {
					return err
				}
			}

			country = strings.ToUpper(strings.TrimSpace(country))

			if len(country) != 2 ||
				country[0] < 'A' || country[0] > 'Z' ||
				country[1] < 'A' || country[1] > 'Z' {
				return fmt.Errorf("invalid country code %q: use a two-letter ISO code", country)
			}

			// Prepare JSON request.
			payload := ConnectRequest{
				CountryCode: country,
			}

			data, err := json.Marshal(payload)
			if err != nil {
				return err
			}

			req, err := http.NewRequestWithContext(
				ctx,
				http.MethodPost,
				connectURL,
				bytes.NewReader(data),
			)
			if err != nil {
				return err
			}

			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Accept", "application/json")

			client := &http.Client{
				Timeout: 60 * time.Second,
			}

			fmt.Printf("Connecting to VPN server: %s...\n", country)

			resp, err := client.Do(req)
			if err != nil {
				return fmt.Errorf("VPN connection request failed: %w", err)
			}
			defer resp.Body.Close()

			body, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
			if err != nil {
				return fmt.Errorf("read VPN API response: %w", err)
			}

			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				return fmt.Errorf(
					"VPN connection failed: HTTP %s\n%s",
					resp.Status,
					strings.TrimSpace(string(body)),
				)
			}

			// Format JSON response when possible.
			var pretty bytes.Buffer
			if json.Indent(&pretty, body, "", "  ") == nil {
				fmt.Fprintln(cmd.OutOrStdout(), pretty.String())
			} else if len(body) > 0 {
				fmt.Fprintln(cmd.OutOrStdout(), string(body))
			}

			fmt.Fprintln(cmd.OutOrStdout())
			fmt.Fprintln(cmd.OutOrStdout(), "VPN connection request successful!")

			return nil
		},
	}

	cmd.Flags().StringVarP(
		&country,
		"country",
		"c",
		"",
		"VPN country code (e.g. US, GB, DE)",
	)

	return cmd
}
