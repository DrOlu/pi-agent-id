package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"pi-agent-id/storage"
)

var (
	deleteName     string
	deleteAddress  string
	deleteForce    bool
)

var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a wallet",
	Long:  `Delete a wallet from storage. This action cannot be undone!`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Find wallet
		var walletName string
		var err error

		if deleteName != "" {
			walletName = deleteName
		} else if deleteAddress != "" {
			walletName, err = storage.FindWalletByAddress(deleteAddress)
			if err != nil {
				return fmt.Errorf("failed to find wallet: %w", err)
			}
			if walletName == "" {
				return fmt.Errorf("no wallet found with address: %s", deleteAddress)
			}
		} else {
			return fmt.Errorf("--name or --address required")
		}

		// Check if wallet exists
		exists, err := storage.WalletExists(walletName)
		if err != nil {
			return fmt.Errorf("failed to check wallet existence: %w", err)
		}
		if !exists {
			return fmt.Errorf("wallet '%s' does not exist", walletName)
		}

		// Confirm deletion
		if !deleteForce {
			fmt.Printf("\n⚠️  WARNING: This will permanently delete wallet '%s'\n", walletName)
			fmt.Println("This action CANNOT be undone!")
			fmt.Print("\nAre you sure? Type 'DELETE' to confirm: ")

			reader := bufio.NewReader(os.Stdin)
			input, err := reader.ReadString('\n')
			if err != nil {
				return fmt.Errorf("failed to read input: %w", err)
			}

			if strings.TrimSpace(input) != "DELETE" {
				fmt.Println("\n❌ Deletion cancelled")
				return nil
			}
		}

		// Delete wallet
		if err := storage.DeleteWallet(walletName); err != nil {
			return fmt.Errorf("failed to delete wallet: %w", err)
		}

		fmt.Printf("\n🗑️  Wallet '%s' has been deleted\n", walletName)
		fmt.Println("⚠️  If you haven't backed up the private key or mnemonic, this wallet is lost forever!")

		return nil
	},
}

func init() {
	deleteCmd.Flags().StringVarP(&deleteName, "name", "n", "", "Wallet name")
	deleteCmd.Flags().StringVarP(&deleteAddress, "address", "a", "", "Wallet address")
	deleteCmd.Flags().BoolVar(&deleteForce, "force", false, "Skip confirmation prompt")
}
