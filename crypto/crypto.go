package crypto

import (
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// SignMessage signs a message using the private key
func SignMessage(privateKey *ecdsa.PrivateKey, message string) (string, error) {
	// Hash the message using Ethereum's message format
	data := []byte(message)
	hash := crypto.Keccak256Hash(data)

	// Sign the hash
	signature, err := crypto.Sign(hash.Bytes(), privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign: %w", err)
	}

	return hex.EncodeToString(signature), nil
}

// VerifySignature verifies an Ethereum signature
func VerifySignature(address, message, signatureHex string) (bool, error) {
	// Parse signature
	sig, err := hex.DecodeString(signatureHex)
	if err != nil {
		return false, fmt.Errorf("invalid signature hex: %w", err)
	}

	// Hash the message
	data := []byte(message)
	hash := crypto.Keccak256Hash(data)

	// Recover public key from signature
	if len(sig) != 65 {
		return false, fmt.Errorf("invalid signature length: %d", len(sig))
	}

	// Ethereum signatures have recovery id in last byte
	sig[64] %= 27
	if sig[64] != 0 && sig[64] != 1 {
		return false, fmt.Errorf("invalid recovery id: %d", sig[64])
	}

	publicKey, err := crypto.SigToPub(hash.Bytes(), sig)
	if err != nil {
		return false, fmt.Errorf("failed to recover public key: %w", err)
	}

	// Verify address matches
	recoveredAddr := crypto.PubkeyToAddress(*publicKey)
	expectedAddr := common.HexToAddress(address)

	return recoveredAddr == expectedAddr, nil
}

// PrivateKeyToHex converts private key to hex string
func PrivateKeyToHex(privateKey *ecdsa.PrivateKey) string {
	return hex.EncodeToString(crypto.FromECDSA(privateKey))
}

// HexToPrivateKey converts hex string to private key
func HexToPrivateKey(hex string) (*ecdsa.PrivateKey, error) {
	if len(hex) >= 2 && hex[:2] == "0x" {
		hex = hex[2:]
	}

	return crypto.HexToECDSA(hex)
}

// GenerateRandomKey generates a new random private key
func GenerateRandomKey() (*ecdsa.PrivateKey, error) {
	return crypto.GenerateKey()
}

// GetAddressFromPrivateKey derives Ethereum address from private key
func GetAddressFromPrivateKey(privateKey *ecdsa.PrivateKey) common.Address {
	publicKey := privateKey.Public().(*ecdsa.PublicKey)
	return crypto.PubkeyToAddress(*publicKey)
}
