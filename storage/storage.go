package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"pi-agent-id/crypto"
	"pi-agent-id/wallet"
)

const (
	appName = "pi-agent-id"
)

// GetConfigDir returns the configuration directory
func GetConfigDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}

	// Support Windows, Linux, macOS
	if os.Getenv("APPDATA") != "" {
		// Windows
		return filepath.Join(os.Getenv("APPDATA"), appName)
	}

	// Linux/macOS
	return filepath.Join(home, ".config", appName)
}

// GetWalletDir returns the wallet storage directory
func GetWalletDir() string {
	return filepath.Join(GetConfigDir(), "wallets")
}

// GetWalletPath returns the full path for a wallet file
func GetWalletPath(name string) string {
	return filepath.Join(GetWalletDir(), name+".json")
}

// WalletExists checks if a wallet exists
func WalletExists(name string) (bool, error) {
	path := GetWalletPath(name)
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

// StoredWallet represents a wallet as stored on disk
type StoredWallet struct {
	Name           string    `json:"name"`
	Address        string    `json:"address"`
	EncryptedKey   string    `json:"encrypted_key"`
	Mnemonic       string    `json:"mnemonic,omitempty"` // Only for HD wallets
	IsHD           bool      `json:"is_hd"`
	Path           string    `json:"path,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// SaveWallet saves a wallet to storage with encryption
func SaveWallet(w *wallet.Wallet, password string) error {
	// Ensure wallet directory exists
	walletDir := GetWalletDir()
	if err := os.MkdirAll(walletDir, 0700); err != nil {
		return fmt.Errorf("failed to create wallet directory: %w", err)
	}

	// Encrypt private key
	privateKeyHex := crypto.PrivateKeyToHex(w.PrivateKey)
	encryptedKey, err := Encrypt(privateKeyHex, password)
	if err != nil {
		return fmt.Errorf("failed to encrypt private key: %w", err)
	}

	// Create stored wallet
	stored := StoredWallet{
		Name:         w.Name,
		Address:      w.Address.Hex(),
		EncryptedKey: encryptedKey,
		IsHD:         w.IsHD,
		Path:         w.Path,
		CreatedAt:    w.CreatedAt,
	}

	// Encrypt mnemonic if present
	if w.Mnemonic != "" {
		encryptedMnemonic, err := Encrypt(w.Mnemonic, password)
		if err != nil {
			return fmt.Errorf("failed to encrypt mnemonic: %w", err)
		}
		stored.Mnemonic = encryptedMnemonic
	}

	// Serialize to JSON
	data, err := json.MarshalIndent(stored, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to serialize wallet: %w", err)
	}

	// Write to file
	path := GetWalletPath(w.Name)
	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("failed to write wallet file: %w", err)
	}

	return nil
}

// LoadWallet loads a wallet from storage
func LoadWallet(name, password string) (*wallet.Wallet, error) {
	path := GetWalletPath(name)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read wallet file: %w", err)
	}

	var stored StoredWallet
	if err := json.Unmarshal(data, &stored); err != nil {
		return nil, fmt.Errorf("failed to parse wallet file: %w", err)
	}

	// Decrypt private key
	privateKeyHex, err := Decrypt(stored.EncryptedKey, password)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt private key (wrong password?): %w", err)
	}

	privateKey, err := crypto.HexToPrivateKey(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	w := &wallet.Wallet{
		Name:       stored.Name,
		Address:    common.HexToAddress(stored.Address),
		PrivateKey: privateKey,
		IsHD:       stored.IsHD,
		Path:       stored.Path,
		CreatedAt:  stored.CreatedAt,
	}

	// Decrypt mnemonic if present
	if stored.Mnemonic != "" {
		mnemonic, err := Decrypt(stored.Mnemonic, password)
		if err != nil {
			return nil, fmt.Errorf("failed to decrypt mnemonic: %w", err)
		}
		w.Mnemonic = mnemonic
	}

	return w, nil
}

// LoadWalletMeta loads only non-sensitive wallet metadata
func LoadWalletMeta(name string) (*wallet.WalletMeta, error) {
	path := GetWalletPath(name)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read wallet file: %w", err)
	}

	var stored StoredWallet
	if err := json.Unmarshal(data, &stored); err != nil {
		return nil, fmt.Errorf("failed to parse wallet file: %w", err)
	}

	return &wallet.WalletMeta{
		Name:      stored.Name,
		Address:   common.HexToAddress(stored.Address),
		IsHD:      stored.IsHD,
		CreatedAt: stored.CreatedAt,
	}, nil
}

// ListWallets returns all wallet names
func ListWallets() ([]string, error) {
	walletDir := GetWalletDir()
	
	// Check if directory exists
	if _, err := os.Stat(walletDir); os.IsNotExist(err) {
		return []string{}, nil
	}

	entries, err := os.ReadDir(walletDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read wallet directory: %w", err)
	}

	var wallets []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".json") {
			name := strings.TrimSuffix(entry.Name(), ".json")
			wallets = append(wallets, name)
		}
	}

	return wallets, nil
}

// FindWalletByAddress finds a wallet name by address
func FindWalletByAddress(address string) (string, error) {
	wallets, err := ListWallets()
	if err != nil {
		return "", err
	}

	searchAddr := strings.ToLower(address)
	for _, name := range wallets {
		meta, err := LoadWalletMeta(name)
		if err != nil {
			continue
		}
		if strings.ToLower(meta.Address.Hex()) == searchAddr {
			return name, nil
		}
	}

	return "", nil
}

// DeleteWallet removes a wallet from storage
func DeleteWallet(name string) error {
	path := GetWalletPath(name)
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("failed to delete wallet: %w", err)
	}
	return nil
}
