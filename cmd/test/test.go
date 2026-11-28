
package testcmd

import (
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"

	vpntest "vpn-tool/src/test"
)

func NewTestCommand() *cobra.Command {
	var ms int

	cmd := &cobra.Command{
		Use:   "test",
		Short: "Run a VPN connection test",
		Long:  "Send a test request to the VPN API.",
		Example: `  vpn-tool test
  vpn-tool test --ms 100
  vpn-tool test --ms 500`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client := vpntest.NewClient()

			fmt.Printf("Running VPN test (ms=%d)...\n", ms)

			result, err := client.Run(cmd.Context(), ms)
			if err != nil {
				return err
			}

			output, err := json.MarshalIndent(result, "", "  ")
			if err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), string(output))
			return nil
		},
	}

	cmd.Flags().IntVar(
		&ms,
		"ms",
		100,
		"Test duration in milliseconds",
	)

	return cmd
}
