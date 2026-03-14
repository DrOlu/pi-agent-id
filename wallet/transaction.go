package wallet

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// Transaction represents an Ethereum transaction
type Transaction struct {
	From     common.Address
	To       common.Address
	Value    *big.Int
	Data     []byte
	GasLimit uint64
	GasPrice *big.Int
	Nonce    uint64
	RPCURL   string
}

// SendTransaction sends a transaction to the network
func SendTransaction(privateKey *ecdsa.PrivateKey, tx *Transaction) (*common.Hash, error) {
	// Create raw transaction
	rawTx, err := CreateRawTransaction(privateKey, tx)
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// Connect to RPC
	client, err := ethclient.Dial(tx.RPCURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RPC: %w", err)
	}
	defer client.Close()

	// Send transaction
	err = client.SendTransaction(context.Background(), rawTx)
	if err != nil {
		return nil, fmt.Errorf("failed to send transaction: %w", err)
	}

	hash := rawTx.Hash()
	return &hash, nil
}

// CreateRawTransaction creates a signed raw transaction
func CreateRawTransaction(privateKey *ecdsa.PrivateKey, tx *Transaction) (*types.Transaction, error) {
	// Connect to RPC
	client, err := ethclient.Dial(tx.RPCURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RPC: %w", err)
	}
	defer client.Close()

	// Get chain ID
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get chain ID: %w", err)
	}

	// Get nonce if not provided
	nonce := tx.Nonce
	if nonce == 0 {
		n, err := client.PendingNonceAt(context.Background(), tx.From)
		if err != nil {
			return nil, fmt.Errorf("failed to get nonce: %w", err)
		}
		nonce = n
	}

	// Get gas price if not provided
	gasPrice := tx.GasPrice
	if gasPrice == nil || gasPrice.Cmp(big.NewInt(0)) == 0 {
		gp, err := client.SuggestGasPrice(context.Background())
		if err != nil {
			return nil, fmt.Errorf("failed to get gas price: %w", err)
		}
		gasPrice = gp
	}

	// Estimate gas if not provided
	gasLimit := tx.GasLimit
	if gasLimit == 0 {
		callMsg := map[string]interface{}{
			"from":     tx.From,
			"to":       tx.To,
			"gasPrice": gasPrice,
			"value":    tx.Value,
			"data":     tx.Data,
		}
		_ = callMsg // Use simplified approach
		// Default to 21000 for simple transfers
		gasLimit = 21000
	}

	// Create transaction
	var rawTx *types.Transaction

	// Use legacy transaction for simplicity
	legacyTx := types.LegacyTx{
		Nonce:    nonce,
		To:       &tx.To,
		Value:    tx.Value,
		Gas:      gasLimit,
		GasPrice: gasPrice,
		Data:     tx.Data,
	}

	rawTx = types.NewTx(&legacyTx)

	// Sign transaction
	signedTx, err := types.SignTx(rawTx, types.NewEIP155Signer(chainID), privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to sign transaction: %w", err)
	}

	return signedTx, nil
}

// GetAddressFromPrivateKey derives address from private key
func GetAddressFromPrivateKey(privateKey *ecdsa.PrivateKey) common.Address {
	publicKey := privateKey.Public().(*ecdsa.PublicKey)
	return crypto.PubkeyToAddress(*publicKey)
}
