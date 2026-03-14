package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"pi-agent-id/storage"
	"pi-agent-id/wallet"
)

var (
	createName     string
	createHD       bool
	createPassword string
	createMnemonic string
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new wallet",
	Long:  `Create a new Ethereum wallet. Can create simple wallets or HD wallets with mnemonic recovery phrases.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if createName == "" {
			return fmt.Errorf("wallet name is required (--name)")
		}

		// Check if wallet already exists
		exists, err := storage.WalletExists(createName)
		if err != nil {
			return fmt.Errorf("failed to check wallet existence: %w", err)
		}
		if exists {
			return fmt.Errorf("wallet '%s' already exists", createName)
		}

		var w *wallet.Wallet
		
		if createHD {
			// Create HD wallet
			fmt.Println("Creating HD wallet with mnemonic...")
			w, err = wallet.CreateHDWallet(createName, createPassword)
			if err != nil {
				return fmt.Errorf("failed to create HD wallet: %w", err)
			}
			
			fmt.Printf("\n📝 Wallet Created Successfully!\n")
			fmt.Printf("Name:     %s\n", w.Name)
			fmt.Printf("Address:  %s\n", w.Address.Hex())
			fmt.Printf("Type:     HD Wallet (BIP39/BIP44)\n")
			fmt.Printf("\n⚠️  IMPORTANT: Save this mnemonic phrase securely!\n")
			fmt.Printf("Mnemonic: %s\n", w.Mnemonic)
			fmt.Printf("\n⚠️  Never share your mnemonic or private key with anyone!\n")
		} else {
			// Create simple wallet
			fmt.Println("Creating simple wallet...")
			w, err = wallet.CreateSimpleWallet(createName, createPassword)
			if err != nil {
				return fmt.Errorf("failed to create wallet: %w", err)
			}
			
			fmt.Printf("\n📝 Wallet Created Successfully!\n")
			fmt.Printf("Name:     %s\n", w.Name)
			fmt.Printf("Address:  %s\n", w.Address.Hex())
			fmt.Printf("Type:     Simple Wallet\n")
		}

		// Save wallet
		if err := storage.SaveWallet(w, createPassword); err != nil {
			return fmt.Errorf("failed to save wallet: %w", err)
		}

		fmt.Printf("\n💾 Wallet saved to: %s\n", storage.GetWalletPath(createName))
		return nil
	},
}

func init() {
	createCmd.Flags().StringVarP(&createName, "name", "n", "", "Wallet name (required)")
	createCmd.Flags().BoolVar(&createHD, "hd", false, "Create HD wallet with mnemonic")
	createCmd.Flags().StringVarP(&createPassword, "password", "p", "", "Password for wallet encryption")
	createCmd.MarkFlagRequired("name")
}
