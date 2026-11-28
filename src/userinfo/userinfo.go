
package userinfo

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/spf13/cobra"

	"vpn-tool/src/auth"
)

const userInfoURL = "https://orbit-gate-access-vault.lovable.app/oauth/userinfo"

type UserInfo struct {
	Sub   string `json:"sub"`
	Email string `json:"email"`
}

func Get(ctx context.Context) (*UserInfo, error) {
	token, err := auth.LoadToken()
	if err != nil {
		return nil, fmt.Errorf("authentication required: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		userInfoURL,
		nil,
	)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	client := &http.Client{
		Timeout: 20 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("userinfo request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	if err != nil {
		return nil, fmt.Errorf("read userinfo response: %w", err)
	}

	if resp.StatusCode == http.StatusUnauthorized ||
		resp.StatusCode == http.StatusForbidden {
		return nil, fmt.Errorf("access token rejected: HTTP %s", resp.Status)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf(
			"userinfo API returned HTTP %s: %s",
			resp.Status,
			string(body),
		)
	}

	var result UserInfo
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("decode userinfo response: %w", err)
	}

	if result.Sub == "" {
		return nil, fmt.Errorf("userinfo response missing sub")
	}

	return &result, nil
}

func NewUserInfoCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "userinfo",
		Short: "Display OAuth user information",
		Long:  "Retrieve the authenticated user's OAuth subject and email.",
		Example: `vpn-tool userinfo`,
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := Get(cmd.Context())
			if err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout())
			fmt.Fprintln(cmd.OutOrStdout(), "========== USER INFO ==========")
			fmt.Fprintf(cmd.OutOrStdout(), "Subject: %s\n", result.Sub)
			fmt.Fprintf(cmd.OutOrStdout(), "Email:   %s\n", result.Email)
			fmt.Fprintln(cmd.OutOrStdout(), "===============================")

			return nil
		},
	}
}
