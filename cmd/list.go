package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"pi-agent-id/storage"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all wallets",
	Long:  `Display a list of all stored wallets with their addresses and types.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		wallets, err := storage.ListWallets()
		if err != nil {
			return fmt.Errorf("failed to list wallets: %w", err)
		}

		if len(wallets) == 0 {
			fmt.Println("No wallets found.")
			fmt.Println("\nCreate a wallet with:")
			fmt.Println("  pi-agent-id create --name mywallet --hd")
			return nil
		}

		fmt.Printf("\n📁 Found %d wallet(s):\n\n", len(wallets))

		// Use tabwriter for alignment
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "NAME\tADDRESS\tTYPE\tCREATED")
		fmt.Fprintln(w, "----\t-------\t----\t-------")

		for _, name := range wallets {
			wallet, err := storage.LoadWalletMeta(name)
			if err != nil {
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", name, "ERROR", "ERROR", "ERROR")
				continue
			}

			walletType := "Simple"
			if wallet.IsHD {
				walletType = "HD"
			}

			fmt.Fprintf(w, "%s\t%s\t%s\t%s\n",
				wallet.Name,
				wallet.Address.Hex(),
				walletType,
				wallet.CreatedAt.Format("2006-01-02"),
			)
		}

		w.Flush()

		fmt.Println("\n💡 Use 'pi-agent-id export --name <name>' to view details")
		return nil
	},
}
