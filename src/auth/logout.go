
package auth

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

func NewLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Logout from VPN Tool",
		Long:  "Remove the locally saved VPN Tool access token.",
		RunE: func(cmd *cobra.Command, args []string) error {
			configDir, err := os.UserConfigDir()
			if err != nil {
				return fmt.Errorf("get config directory: %w", err)
			}

			tokenFile := filepath.Join(
				configDir,
				"vpn-tool",
				"auth.json",
			)

			err = os.Remove(tokenFile)

			if errors.Is(err, os.ErrNotExist) {
				fmt.Fprintln(cmd.OutOrStdout(), "Already logged out.")
				return nil
			}

			if err != nil {
				return fmt.Errorf("remove authentication file: %w", err)
			}

			fmt.Fprintln(cmd.OutOrStdout(), "Logout successful!")
			fmt.Fprintln(cmd.OutOrStdout(), "Local access token removed.")
			fmt.Fprintln(cmd.OutOrStdout(), "You must login to use VPN Tool again.")

			return nil
		},
	}
}
