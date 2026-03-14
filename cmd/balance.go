package cmd

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/spf13/cobra"
)

var (
	balanceAddress string
	balanceRPC     string
)

var balanceCmd = &cobra.Command{
	Use:   "balance",
	Short: "Check ETH balance",
	Long:  `Check the ETH balance of an address on the specified network.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if balanceAddress == "" {
			return fmt.Errorf("address is required (--address)")
		}

		// Connect to RPC
		client, err := ethclient.Dial(balanceRPC)
		if err != nil {
			return fmt.Errorf("failed to connect to RPC: %w", err)
		}
		defer client.Close()

		// Get balance
		address := common.HexToAddress(balanceAddress)
		balance, err := client.BalanceAt(context.Background(), address, nil)
		if err != nil {
			return fmt.Errorf("failed to get balance: %w", err)
		}

		// Get pending balance (including pending transactions)
		pendingBalance, err := client.PendingBalanceAt(context.Background(), address)
		if err != nil {
			return fmt.Errorf("failed to get pending balance: %w", err)
		}

		// Convert to ETH
		ethBalance := new(big.Float).Quo(
			new(big.Float).SetInt(balance),
			big.NewFloat(1e18),
		)
		pendingEth := new(big.Float).Quo(
			new(big.Float).SetInt(pendingBalance),
			big.NewFloat(1e18),
		)

		fmt.Printf("\n💰 Balance for %s\n", balanceAddress)
		fmt.Printf("Network:  %s\n", balanceRPC)
		fmt.Printf("\nConfirmed Balance:\n")
		fmt.Printf("  Wei:    %s\n", balance.String())
		fmt.Printf("  ETH:    %.18f\n", ethBalance)
		fmt.Printf("\nPending Balance:\n")
		fmt.Printf("  Wei:    %s\n", pendingBalance.String())
		fmt.Printf("  ETH:    %.18f\n", pendingEth)

		if pendingBalance.Cmp(balance) != 0 {
			fmt.Printf("\n⚠️  Pending transactions detected\n")
		}

		return nil
	},
}

func init() {
	balanceCmd.Flags().StringVarP(&balanceAddress, "address", "a", "", "Address to check (required)")
	balanceCmd.Flags().StringVar(&balanceRPC, "rpc", "https://mainnet.infura.io/v3/default", "RPC endpoint")
	balanceCmd.MarkFlagRequired("address")
}
