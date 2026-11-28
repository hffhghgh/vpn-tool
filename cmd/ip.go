
package cmd

import (
	"github.com/spf13/cobra"

	ipcmd "vpn-tool/src/ip"
)

func init() {
	rootCmd.AddCommand(ipcmd.NewIPCmd())
}
