
package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"
)

const (
	deviceCodeURL = "https://orbit-gate-access-vault.lovable.app/oauth/device/code"
	tokenURL      = "https://orbit-gate-access-vault.lovable.app/oauth/token"
)

type DeviceResponse struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete"`
	ExpiresIn               int    `json:"expires_in"`
	Interval                int    `json:"interval"`
}

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
	Scope       string `json:"scope"`
	Error       string `json:"error"`
	Description string `json:"error_description"`
}

type StoredAuth struct {
	AccessToken string    `json:"access_token"`
	TokenType   string    `json:"token_type"`
	ExpiresIn   int       `json:"expires_in"`
	Scope       string    `json:"scope"`
	CreatedAt   time.Time `json:"created_at"`
}

func NewLoginCmd() *cobra.Command {
	var (
		clientID  string
		scopes    []string
		token     string
		withToken bool
	)

	cmd := &cobra.Command{
		Use:   "login",
		Short: "Login to VPN Tool",
		Long:  "Authenticate VPN Tool using OAuth device authorization or an API token.",
		Example: `vpn-tool auth login
vpn-tool auth login --client-id CLIENT_ID
vpn-tool auth login --scope openid,email
vpn-tool auth login --token YOUR_API_TOKEN
echo "$API_TOKEN" | vpn-tool auth login --with-token`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if token != "" && withToken {
				return errors.New("use either --token or --with-token, not both")
			}

			if token != "" {
				return saveToken(token, "Bearer", 0, "")
			}

			if withToken {
				data, err := io.ReadAll(io.LimitReader(cmd.InOrStdin(), 1024*1024))
				if err != nil {
					return fmt.Errorf("read stdin token: %w", err)
				}

				return saveToken(strings.TrimSpace(string(data)), "Bearer", 0, "")
			}

			if clientID == "" {
				prompt := &survey.Input{
					Message: "Enter OAuth Client ID:",
				}

				if err := survey.AskOne(
					prompt,
					&clientID,
					survey.WithValidator(survey.Required),
				); err != nil {
					return err
				}
			}

			clientID = strings.TrimSpace(clientID)
			if clientID == "" {
				return errors.New("client ID is required")
			}

			if len(scopes) == 0 {
				scopes = []string{"openid", "email"}
			}

			return deviceLogin(cmd.Context(), clientID, scopes)
		},
	}

	cmd.Flags().StringVar(&clientID, "client-id", "", "OAuth client ID")
	cmd.Flags().StringSliceVar(
		&scopes,
		"scope",
		[]string{"openid", "email"},
		"OAuth scopes (comma-separated)",
	)
	cmd.Flags().StringVar(&token, "token", "", "API access token")
	cmd.Flags().BoolVar(&withToken, "with-token", false, "Read API token from stdin")

	return cmd
}

func deviceLogin(ctx context.Context, clientID string, scopes []string) error {
	client := &http.Client{
		Timeout: 20 * time.Second,
	}

	// Step 1: Request device code.
	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("scope", strings.Join(scopes, " "))

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		deviceCodeURL,
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("device authorization request: %w", err)
	}

	var device DeviceResponse
	decodeErr := json.NewDecoder(io.LimitReader(resp.Body, 1024*1024)).Decode(&device)
	resp.Body.Close()

	if decodeErr != nil {
		return fmt.Errorf("decode device response: %w", decodeErr)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("device authorization failed: HTTP %s", resp.Status)
	}

	if device.DeviceCode == "" {
		return errors.New("server returned an empty device_code")
	}

	if device.Interval <= 0 {
		device.Interval = 5
	}

	if device.ExpiresIn <= 0 {
		device.ExpiresIn = 900
	}

	fmt.Println()
	fmt.Println("========== VPN TOOL LOGIN ==========")
	fmt.Printf("User Code: %s\n", device.UserCode)

	if device.VerificationURIComplete != "" {
		fmt.Printf("Verification URL: %s\n", device.VerificationURIComplete)
	} else {
		fmt.Printf("Verification URL: %s\n", device.VerificationURI)
	}

	fmt.Println("Waiting for authorization...")

	deadline := time.Now().Add(time.Duration(device.ExpiresIn) * time.Second)

	// Step 2: Poll OAuth token endpoint.
	for time.Now().Before(deadline) {
		timer := time.NewTimer(time.Duration(device.Interval) * time.Second)

		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}

		form := url.Values{}
		form.Set("grant_type", "urn:ietf:params:oauth:grant-type:device_code")
		form.Set("device_code", device.DeviceCode)
		form.Set("client_id", clientID)

		req, err := http.NewRequestWithContext(
			ctx,
			http.MethodPost,
			tokenURL,
			strings.NewReader(form.Encode()),
		)
		if err != nil {
			return err
		}

		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("token request: %w", err)
		}

		body, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
		resp.Body.Close()

		if err != nil {
			return err
		}

		var result TokenResponse
		if err := json.Unmarshal(body, &result); err != nil {
			return fmt.Errorf("decode token response: %w", err)
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 &&
			result.AccessToken != "" {

			tokenType := result.TokenType
			if tokenType == "" {
				tokenType = "Bearer"
			}

			if err := saveToken(
				result.AccessToken,
				tokenType,
				result.ExpiresIn,
				result.Scope,
			); err != nil {
				return err
			}

			fmt.Println()
			fmt.Println("Login successful!")
			fmt.Println("Authenticated with VPN Tool.")
			fmt.Println("You can now use VPN commands.")

			return nil
		}

		switch result.Error {
		case "authorization_pending":
			fmt.Print(".")
			continue

		case "slow_down":
			device.Interval += 5
			fmt.Println("\nPolling interval increased.")
			continue

		case "access_denied":
			return errors.New("authorization denied")

		case "expired_token":
			return errors.New("device authorization code expired")

		default:
			if result.Error != "" {
				return fmt.Errorf("OAuth error: %s: %s",
					result.Error, result.Description)
			}

			return fmt.Errorf("token endpoint HTTP %s: %s",
				resp.Status, strings.TrimSpace(string(body)))
		}
	}

	return errors.New("device authorization timed out")
}

func saveToken(token, tokenType string, expiresIn int, scope string) error {
	token = strings.TrimSpace(token)

	if token == "" {
		return errors.New("API access token cannot be empty")
	}

	if tokenType == "" {
		tokenType = "Bearer"
	}

	auth := StoredAuth{
		AccessToken: token,
		TokenType:   tokenType,
		ExpiresIn:   expiresIn,
		Scope:       scope,
		CreatedAt:   time.Now().UTC(),
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		return err
	}

	dir := filepath.Join(configDir, "vpn-tool")

	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}

	data, err := json.MarshalIndent(auth, "", "  ")
	if err != nil {
		return err
	}

	path := filepath.Join(dir, "auth.json")

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("save authentication: %w", err)
	}

	return nil
}

func LoadToken() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	path := filepath.Join(configDir, "vpn-tool", "auth.json")

	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	var stored StoredAuth
	if err := json.Unmarshal(data, &stored); err != nil {
		return "", err
	}

	if stored.AccessToken == "" {
		return "", errors.New("no access token found")
	}

	if stored.ExpiresIn > 0 &&
		time.Since(stored.CreatedAt) >= time.Duration(stored.ExpiresIn)*time.Second {
		return "", errors.New("access token expired; please login again")
	}

	return stored.AccessToken, nil
}

func Authenticated() bool {
	token, err := LoadToken()
	return err == nil && token != ""
}
