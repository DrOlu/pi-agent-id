package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"pi-agent-id/storage"
	"pi-agent-id/wallet"
)

var (
	importName      string
	importKey       string
	importMnemonic  string
	importKeystore  string
	importPassword  string
	importKSPassword string
)

var importCmd = &cobra.Command{
	Use:   "import",
	Short: "Import an existing wallet",
	Long:  `Import a wallet from private key, mnemonic phrase, or keystore file.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if importName == "" {
			return fmt.Errorf("wallet name is required (--name)")
		}

		// Check if wallet already exists
		exists, err := storage.WalletExists(importName)
		if err != nil {
			return fmt.Errorf("failed to check wallet existence: %w", err)
		}
		if exists {
			return fmt.Errorf("wallet '%s' already exists", importName)
		}

		// Count import sources
		sources := 0
		if importKey != "" {
			sources++
		}
		if importMnemonic != "" {
			sources++
		}
		if importKeystore != "" {
			sources++
		}

		if sources == 0 {
			return fmt.Errorf("one import source required: --key, --mnemonic, or --keystore")
		}
		if sources > 1 {
			return fmt.Errorf("only one import source allowed at a time")
		}

		var w *wallet.Wallet

		switch {
		case importKey != "":
			fmt.Println("Importing from private key...")
			w, err = wallet.ImportFromPrivateKey(importName, importKey, importPassword)
			if err != nil {
				return fmt.Errorf("failed to import from private key: %w", err)
			}

		case importMnemonic != "":
			fmt.Println("Importing from mnemonic...")
			words := strings.Fields(importMnemonic)
			w, err = wallet.ImportFromMnemonic(importName, words, importPassword)
			if err != nil {
				return fmt.Errorf("failed to import from mnemonic: %w", err)
			}
			w.Mnemonic = importMnemonic // Store for display

		case importKeystore != "":
			fmt.Println("Importing from keystore...")
			w, err = wallet.ImportFromKeystore(importName, importKeystore, importKSPassword, importPassword)
			if err != nil {
				return fmt.Errorf("failed to import from keystore: %w", err)
			}
		}

		fmt.Printf("\n📝 Wallet Imported Successfully!\n")
		fmt.Printf("Name:     %s\n", w.Name)
		fmt.Printf("Address:  %s\n", w.Address.Hex())
		if w.Mnemonic != "" {
			fmt.Printf("Type:     HD Wallet\n")
		} else {
			fmt.Printf("Type:     Simple Wallet\n")
		}

		// Save wallet
		if err := storage.SaveWallet(w, importPassword); err != nil {
			return fmt.Errorf("failed to save wallet: %w", err)
		}

		fmt.Printf("\n💾 Wallet saved to: %s\n", storage.GetWalletPath(importName))
		return nil
	},
}

func init() {
	importCmd.Flags().StringVarP(&importName, "name", "n", "", "Wallet name (required)")
	importCmd.Flags().StringVarP(&importKey, "key", "k", "", "Private key to import (hex string)")
	importCmd.Flags().StringVarP(&importMnemonic, "mnemonic", "m", "", "Mnemonic phrase to import (12/24 words)")
	importCmd.Flags().StringVar(&importKeystore, "keystore", "", "Path to keystore file")
	importCmd.Flags().StringVarP(&importPassword, "password", "p", "", "Password for new wallet encryption")
	importCmd.Flags().StringVar(&importKSPassword, "keystore-password", "", "Password for keystore file (if different)")
	importCmd.MarkFlagRequired("name")
}
