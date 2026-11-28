
package countriescmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"vpn-tool/src/countries"
)

func NewCountriesCommand() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:     "countries",
		Aliases: []string{"country", "locations"},
		Short:   "List available VPN countries",
		Long:    "Retrieve available VPN countries and their flags from Orbit Gate.",
		Example: `vpn-tool countries
vpn-tool countries --json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			items, err := countries.GetCountries(context.Background())
			if err != nil {
				return fmt.Errorf("get VPN countries: %w", err)
			}

			if jsonOutput {
				return printJSON(cmd.OutOrStdout(), items)
			}

			out := cmd.OutOrStdout()

			fmt.Fprintln(out, "========== VPN COUNTRIES ==========")
			fmt.Fprintf(out, "Available countries: %d\n\n", len(items))

			for i, country := range items {
				flag := country.Flag
				if flag == "" {
					flag = "🌍"
				}

				code := country.Code
				if code == "" {
					code = country.ISO
				}

				fmt.Fprintf(
					out,
					"%2d. %s %-25s (%s)\n",
					i+1,
					flag,
					country.Name,
					code,
				)
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output JSON")

	return cmd
}
