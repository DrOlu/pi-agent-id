package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"pi-agent-id/storage"
	"pi-agent-id/wallet"
)

var (
	recoverMnemonic  string
	recoverName      string
	recoverPassword  string
	recoverPath      string
)

var recoverCmd = &cobra.Command{
	Use:   "recover",
	Short: "Recover wallet from mnemonic",
	Long:  `Recover a wallet using a mnemonic phrase (BIP39). This creates a new wallet file from existing words.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if recoverMnemonic == "" {
			return fmt.Errorf("mnemonic is required (--mnemonic)")
		}
		if recoverName == "" {
			return fmt.Errorf("new wallet name is required (--name)")
		}

		// Check if wallet already exists
		exists, err := storage.WalletExists(recoverName)
		if err != nil {
			return fmt.Errorf("failed to check wallet existence: %w", err)
		}
		if exists {
			return fmt.Errorf("wallet '%s' already exists", recoverName)
		}

		// Parse mnemonic
		words := strings.Fields(recoverMnemonic)
		fmt.Printf("Mnemonic has %d words\n", len(words))

		// Validate word count
		if len(words) != 12 && len(words) != 15 && len(words) != 18 && len(words) != 21 && len(words) != 24 {
			return fmt.Errorf("invalid mnemonic: expected 12, 15, 18, 21, or 24 words, got %d", len(words))
		}

		// Recover wallet
		fmt.Println("Recovering wallet from mnemonic...")
		w, err := wallet.ImportFromMnemonic(recoverName, words, recoverPassword)
		if err != nil {
			return fmt.Errorf("failed to recover wallet: %w", err)
		}

		// Store mnemonic for reference
		w.Mnemonic = recoverMnemonic

		fmt.Printf("\n🔓 Wallet Recovered Successfully!\n")
		fmt.Printf("Name:     %s\n", w.Name)
		fmt.Printf("Address:  %s\n", w.Address.Hex())
		fmt.Printf("Path:     %s\n", recoverPath)

		// Save wallet
		if err := storage.SaveWallet(w, recoverPassword); err != nil {
			return fmt.Errorf("failed to save wallet: %w", err)
		}

		fmt.Printf("\n💾 Wallet saved to: %s\n", storage.GetWalletPath(recoverName))
		fmt.Println("\n✅ Recovery complete!")
		fmt.Println("Tip: Always verify the address matches your expected wallet before using it.")

		return nil
	},
}

func init() {
	recoverCmd.Flags().StringVarP(&recoverMnemonic, "mnemonic", "m", "", "Mnemonic phrase (required)")
	recoverCmd.Flags().StringVarP(&recoverName, "name", "n", "", "New wallet name (required)")
	recoverCmd.Flags().StringVarP(&recoverPassword, "password", "p", "", "Password for wallet encryption")
	recoverCmd.Flags().StringVar(&recoverPath, "path", "m/44'/60'/0'/0/0", "Derivation path (default: Ethereum)")
	recoverCmd.MarkFlagRequired("mnemonic")
	recoverCmd.MarkFlagRequired("name")
}
