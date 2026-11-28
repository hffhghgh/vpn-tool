
package authcmd

import (
	"github.com/spf13/cobra"

	vpnauth "vpn-tool/src/auth"
)

func NewAuthCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Manage VPN Tool authentication",
		Long: `Manage VPN Tool authentication.

Available commands:
  login    Login to VPN Tool
  status   Check authentication status
  logout   Remove saved authentication`,
	}

	cmd.AddCommand(vpnauth.NewLoginCmd())
	cmd.AddCommand(vpnauth.NewStatusCmd())
	cmd.AddCommand(vpnauth.NewLogoutCmd())

	return cmd
}
