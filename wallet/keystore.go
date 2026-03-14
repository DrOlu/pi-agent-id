package wallet

import (
	"crypto/ecdsa"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ethereum/go-ethereum/accounts/keystore"
)

// ImportFromKeystore imports a wallet from a keystore file
func ImportFromKeystore(name, keystorePath, keystorePassword, walletPassword string) (*Wallet, error) {
	// Read keystore file
	keystoreJSON, err := os.ReadFile(keystorePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read keystore file: %w", err)
	}

	// Decrypt keystore
	key, err := keystore.DecryptKey(keystoreJSON, keystorePassword)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt keystore (wrong password?): %w", err)
	}

	publicKey := key.PrivateKey.Public().(*ecdsa.PublicKey)

	return &Wallet{
		Name:       name,
		Address:    key.Address,
		PrivateKey: key.PrivateKey,
		PublicKey:  publicKey,
		IsHD:       false,
		CreatedAt:  time.Now(),
	}, nil
}

// ToKeystore returns the wallet as a keystore JSON
func (w *Wallet) ToKeystore(password string) ([]byte, error) {
	// Create temporary keystore
	tempDir, err := os.MkdirTemp("", "pi-agent-id-keystore-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tempDir)

	ks := keystore.NewKeyStore(tempDir, keystore.StandardScryptN, keystore.StandardScryptP)

	// Import key
	account, err := ks.ImportECDSA(w.PrivateKey, password)
	if err != nil {
		return nil, fmt.Errorf("failed to import key: %w", err)
	}

	// Read the keystore file
	walletFile := filepath.Join(tempDir, account.URL.Path)
	keystoreJSON, err := os.ReadFile(walletFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read keystore: %w", err)
	}

	return keystoreJSON, nil
}

// KeystoreMetadata represents metadata from a keystore file
type KeystoreMetadata struct {
	Address string `json:"address"`
	Version int    `json:"version"`
}

// ExtractKeystoreAddress extracts the address from a keystore without decrypting
func ExtractKeystoreAddress(keystorePath string) (string, error) {
	keystoreJSON, err := os.ReadFile(keystorePath)
	if err != nil {
		return "", fmt.Errorf("failed to read keystore: %w", err)
	}

	var meta KeystoreMetadata
	if err := json.Unmarshal(keystoreJSON, &meta); err != nil {
		return "", fmt.Errorf("failed to parse keystore: %w", err)
	}

	return "0x" + meta.Address, nil
}
