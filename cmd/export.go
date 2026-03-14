package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"pi-agent-id/crypto"
	"pi-agent-id/storage"
)

var (
	exportName     string
	exportAddress  string
	exportPassword string
	exportPrivKey  bool
	exportMnemonic bool
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export wallet data",
	Long:  `Export private key or mnemonic from a wallet. Use with caution!`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// Find wallet
		var walletName string
		var err error

		if exportName != "" {
			walletName = exportName
		} else if exportAddress != "" {
			walletName, err = storage.FindWalletByAddress(exportAddress)
			if err != nil {
				return fmt.Errorf("failed to find wallet: %w", err)
			}
			if walletName == "" {
				return fmt.Errorf("no wallet found with address: %s", exportAddress)
			}
		} else {
			return fmt.Errorf("--name or --address required")
		}

		// Load wallet
		w, err := storage.LoadWallet(walletName, exportPassword)
		if err != nil {
			return fmt.Errorf("failed to load wallet: %w", err)
		}

		fmt.Printf("\n🔐 Exporting wallet: %s\n", w.Name)
		fmt.Printf("Address: %s\n", w.Address.Hex())

		if exportPrivKey {
			privateKeyHex := crypto.PrivateKeyToHex(w.PrivateKey)
			fmt.Printf("\n⚠️  PRIVATE KEY (keep secret!):\n%s\n", privateKeyHex)
		}

		if exportMnemonic {
			if w.Mnemonic == "" {
				fmt.Println("\n❌ This wallet was not created with a mnemonic (not an HD wallet)")
			} else {
				fmt.Printf("\n⚠️  MNEMONIC PHRASE (keep secret!):\n%s\n", w.Mnemonic)
			}
		}

		if !exportPrivKey && !exportMnemonic {
			fmt.Println("\nℹ️  Use --private-key or --mnemonic flag to export sensitive data")
			fmt.Printf("Wallet Type: %s\n", func() string {
				if w.IsHD {
					return "HD Wallet (has mnemonic)"
				}
				return "Simple Wallet (no mnemonic)"
			}())
		}

		fmt.Println("\n⚠️  Never share private keys or mnemonics with anyone!")
		return nil
	},
}

func init() {
	exportCmd.Flags().StringVarP(&exportName, "name", "n", "", "Wallet name")
	exportCmd.Flags().StringVarP(&exportAddress, "address", "a", "", "Wallet address")
	exportCmd.Flags().StringVarP(&exportPassword, "password", "p", "", "Wallet password")
	exportCmd.Flags().BoolVar(&exportPrivKey, "private-key", false, "Export private key")
	exportCmd.Flags().BoolVar(&exportMnemonic, "mnemonic", false, "Export mnemonic (HD wallets only)")
}
