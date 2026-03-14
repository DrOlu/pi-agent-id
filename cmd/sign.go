package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"pi-agent-id/crypto"
	"pi-agent-id/storage"
)

var (
	signAddress  string
	signMessage  string
	signPassword string
)

var signCmd = &cobra.Command{
	Use:   "sign",
	Short: "Sign a message",
	Long:  `Sign a message using the private key of the specified wallet.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if signAddress == "" {
			return fmt.Errorf("address is required (--address)")
		}
		if signMessage == "" {
			return fmt.Errorf("message is required (--message)")
		}

		// Find wallet by address
		walletName, err := storage.FindWalletByAddress(signAddress)
		if err != nil {
			return fmt.Errorf("failed to find wallet: %w", err)
		}
		if walletName == "" {
			return fmt.Errorf("no wallet found with address: %s", signAddress)
		}

		// Load wallet
		w, err := storage.LoadWallet(walletName, signPassword)
		if err != nil {
			return fmt.Errorf("failed to load wallet: %w", err)
		}

		// Sign message
		signature, err := crypto.SignMessage(w.PrivateKey, signMessage)
		if err != nil {
			return fmt.Errorf("failed to sign message: %w", err)
		}

		fmt.Printf("\n✍️  Message Signed\n")
		fmt.Printf("Wallet:    %s\n", w.Name)
		fmt.Printf("Address:   %s\n", signAddress)
		fmt.Printf("Message:   %s\n", signMessage)
		fmt.Printf("\nSignature:\n%s\n", signature)

		// Verify signature
		valid, err := crypto.VerifySignature(signAddress, signMessage, signature)
		if err != nil {
			return fmt.Errorf("failed to verify signature: %w", err)
		}
		if valid {
			fmt.Println("\n✅ Signature verified successfully")
		} else {
			fmt.Println("\n⚠️  Signature verification failed")
		}

		return nil
	},
}

func init() {
	signCmd.Flags().StringVarP(&signAddress, "address", "a", "", "Wallet address (required)")
	signCmd.Flags().StringVarP(&signMessage, "message", "m", "", "Message to sign (required)")
	signCmd.Flags().StringVarP(&signPassword, "password", "p", "", "Wallet password")
	signCmd.MarkFlagRequired("address")
	signCmd.MarkFlagRequired("message")
}
