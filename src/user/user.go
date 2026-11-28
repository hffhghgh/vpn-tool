
package user

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"vpn-tool/src/auth"
)

const userAPIURL = "https://orbit-gate-access-vault.lovable.app/api/v4/user"

func NewUserCmd() *cobra.Command {
	var output string

	cmd := &cobra.Command{
		Use:   "user",
		Short: "Get authenticated user profile",
		Long:  "Fetch the Orbit Gate user profile and save the JSON response to user.json.",
		Example: `vpn-tool user
vpn-tool user --output ./user.json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()

			token, err := auth.LoadToken()
			if err != nil {
				return fmt.Errorf(
					"authentication required: run vpn-tool auth login",
				)
			}

			body, err := FetchUser(ctx, token)
			if err != nil {
				return err
			}

			path := output
			if path == "" {
				path, err = UserFilePath()
				if err != nil {
					return err
				}
			}

			if err := SaveUser(path, body); err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), "User profile retrieved successfully!")
			fmt.Fprintf(cmd.OutOrStdout(), "Saved: %s\n", path)

			return nil
		},
	}

	cmd.Flags().StringVar(
		&output,
		"output",
		"",
		"Output JSON file path (default: user.json in config directory)",
	)

	return cmd
}

// FetchUser retrieves the authenticated user profile.
func FetchUser(ctx context.Context, token string) ([]byte, error) {
	if strings.TrimSpace(token) == "" {
		return nil, fmt.Errorf("access token is empty")
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		userAPIURL,
		nil,
	)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("user API request failed: %w", err)
	}
	defer resp.Body.Close()

	response, err := io.ReadAll(io.LimitReader(resp.Body, 5*1024*1024))
	if err != nil {
		return nil, fmt.Errorf("read user response: %w", err)
	}

	if resp.StatusCode == http.StatusUnauthorized ||
		resp.StatusCode == http.StatusForbidden {
		return nil, fmt.Errorf("access token rejected: HTTP %s", resp.Status)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf(
			"user API returned HTTP %s: %s",
			resp.Status,
			strings.TrimSpace(string(response)),
		)
	}

	// Validate JSON response.
	var data json.RawMessage
	if err := json.Unmarshal(response, &data); err != nil {
		return nil, fmt.Errorf("invalid user JSON response: %w", err)
	}

	return json.MarshalIndent(data, "", "  ")
}

// UserFilePath returns the default user.json location.
func UserFilePath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	dir := filepath.Join(configDir, "vpn-tool")

	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}

	return filepath.Join(dir, "user.json"), nil
}

// SaveUser saves the API JSON response to user.json.
func SaveUser(path string, data []byte) error {
	if !json.Valid(data) {
		return fmt.Errorf("invalid JSON data")
	}

	dir := filepath.Dir(path)

	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create user directory: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("save user profile: %w", err)
	}

	return nil
}

// LoadUser reads the previously saved user.json.
func LoadUser() (json.RawMessage, error) {
	path, err := UserFilePath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	if !json.Valid(data) {
		return nil, fmt.Errorf("saved user.json contains invalid JSON")
	}

	return json.RawMessage(data), nil
}
