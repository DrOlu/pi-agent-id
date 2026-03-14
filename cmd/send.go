package cmd

import (
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/spf13/cobra"
	"pi-agent-id/storage"
	"pi-agent-id/wallet"
)

var (
	sendFrom     string
	sendTo       string
	sendAmount   string
	sendData     string
	sendGasLimit uint64
	sendGasPrice string
	sendNonce    uint64
	sendRPC      string
	sendPassword string
	sendDryRun   bool
)

var sendCmd = &cobra.Command{
	Use:   "send",
	Short: "Send ETH transaction",
	Long:  `Create and send an Ethereum transaction. Requires wallet password to sign.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if sendFrom == "" || sendTo == "" || sendAmount == "" {
			return fmt.Errorf("--from, --to, and --amount are required")
		}

		// Find wallet by address
		walletName, err := storage.FindWalletByAddress(sendFrom)
		if err != nil {
			return fmt.Errorf("failed to find wallet: %w", err)
		}
		if walletName == "" {
			return fmt.Errorf("no wallet found with address: %s", sendFrom)
		}

		// Load wallet
		w, err := storage.LoadWallet(walletName, sendPassword)
		if err != nil {
			return fmt.Errorf("failed to load wallet: %w", err)
		}

		// Parse amount
		amount, ok := new(big.Int).SetString(sendAmount, 10)
		if !ok {
			return fmt.Errorf("invalid amount: %s", sendAmount)
		}

		// Prepare transaction
		tx := &wallet.Transaction{
			From:     common.HexToAddress(sendFrom),
			To:       common.HexToAddress(sendTo),
			Value:    amount,
			RPCURL:   sendRPC,
			GasLimit: sendGasLimit,
		}

		if sendData != "" {
			tx.Data = common.Hex2Bytes(sendData)
		}

		if sendGasPrice != "" {
			gp, ok := new(big.Int).SetString(sendGasPrice, 10)
			if !ok {
				return fmt.Errorf("invalid gas price: %s", sendGasPrice)
			}
			tx.GasPrice = gp
		}

		if sendNonce > 0 {
			tx.Nonce = sendNonce
		}

		fmt.Printf("\n💸 Transaction Details:\n")
		fmt.Printf("From:     %s\n", sendFrom)
		fmt.Printf("To:       %s\n", sendTo)
		fmt.Printf("Amount:   %s wei\n", amount.String())
		fmt.Printf("RPC:      %s\n", sendRPC)

		if sendDryRun {
			fmt.Println("\n🧪 Dry run mode - transaction not sent")
			rawTx, err := wallet.CreateRawTransaction(w.PrivateKey, tx)
			if err != nil {
				return fmt.Errorf("failed to create raw transaction: %w", err)
			}
			fmt.Printf("Raw TX: 0x%x\n", rawTx)
			return nil
		}

		// Send transaction
		txHash, err := wallet.SendTransaction(w.PrivateKey, tx)
		if err != nil {
			return fmt.Errorf("failed to send transaction: %w", err)
		}

		fmt.Printf("\n✅ Transaction Sent!\n")
		fmt.Printf("Hash: %s\n", txHash.Hex())

		return nil
	},
}

func init() {
	sendCmd.Flags().StringVar(&sendFrom, "from", "", "Sender address (required)")
	sendCmd.Flags().StringVar(&sendTo, "to", "", "Recipient address (required)")
	sendCmd.Flags().StringVar(&sendAmount, "amount", "", "Amount in wei (required)")
	sendCmd.Flags().StringVar(&sendData, "data", "", "Transaction data (hex)")
	sendCmd.Flags().Uint64Var(&sendGasLimit, "gas-limit", 21000, "Gas limit")
	sendCmd.Flags().StringVar(&sendGasPrice, "gas-price", "", "Gas price in wei (auto if not set)")
	sendCmd.Flags().Uint64Var(&sendNonce, "nonce", 0, "Nonce (auto if not set)")
	sendCmd.Flags().StringVar(&sendRPC, "rpc", "https://mainnet.infura.io/v3/default", "RPC endpoint")
	sendCmd.Flags().StringVarP(&sendPassword, "password", "p", "", "Wallet password")
	sendCmd.Flags().BoolVar(&sendDryRun, "dry-run", false, "Create but don't send transaction")
}
