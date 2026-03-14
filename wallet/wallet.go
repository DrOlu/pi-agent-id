package wallet

import (
	"crypto/ecdsa"
	"fmt"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/tyler-smith/go-bip39"
)

// Wallet represents an Ethereum wallet
type Wallet struct {
	Name       string
	Address    common.Address
	PrivateKey *ecdsa.PrivateKey
	PublicKey  *ecdsa.PublicKey
	Mnemonic   string         // Only for HD wallets
	IsHD       bool
	Path       string         // Derivation path for HD wallets
	CreatedAt  time.Time
}

// WalletMeta contains non-sensitive wallet information
type WalletMeta struct {
	Name      string
	Address   common.Address
	IsHD      bool
	CreatedAt time.Time
}

// CreateSimpleWallet creates a new simple wallet with random key
func CreateSimpleWallet(name, password string) (*Wallet, error) {
	privateKey, err := crypto.GenerateKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate key: %w", err)
	}

	publicKey := privateKey.Public().(*ecdsa.PublicKey)
	address := crypto.PubkeyToAddress(*publicKey)

	return &Wallet{
		Name:       name,
		Address:    address,
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		IsHD:       false,
		CreatedAt:  time.Now(),
	}, nil
}

// CreateHDWallet creates a new HD wallet with mnemonic
func CreateHDWallet(name, password string) (*Wallet, error) {
	// Generate mnemonic
	entropy, err := bip39.NewEntropy(128) // 12 words
	if err != nil {
		return nil, fmt.Errorf("failed to generate entropy: %w", err)
	}

	mnemonic, err := bip39.NewMnemonic(entropy)
	if err != nil {
		return nil, fmt.Errorf("failed to generate mnemonic: %w", err)
	}

	// Generate seed
	seed := bip39.NewSeed(mnemonic, password)

	// Derive key (simplified - in production use proper BIP44 derivation)
	privateKey, err := crypto.ToECDSA(seed[:32])
	if err != nil {
		return nil, fmt.Errorf("failed to derive key: %w", err)
	}

	publicKey := privateKey.Public().(*ecdsa.PublicKey)
	address := crypto.PubkeyToAddress(*publicKey)

	return &Wallet{
		Name:       name,
		Address:    address,
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		Mnemonic:   mnemonic,
		IsHD:       true,
		Path:       "m/44'/60'/0'/0/0",
		CreatedAt:  time.Now(),
	}, nil
}

// ImportFromPrivateKey imports a wallet from a hex private key
func ImportFromPrivateKey(name, privateKeyHex, password string) (*Wallet, error) {
	// Remove 0x prefix if present
	if len(privateKeyHex) >= 2 && privateKeyHex[:2] == "0x" {
		privateKeyHex = privateKeyHex[2:]
	}

	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		return nil, fmt.Errorf("invalid private key: %w", err)
	}

	publicKey := privateKey.Public().(*ecdsa.PublicKey)
	address := crypto.PubkeyToAddress(*publicKey)

	return &Wallet{
		Name:       name,
		Address:    address,
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		IsHD:       false,
		CreatedAt:  time.Now(),
	}, nil
}

// ImportFromMnemonic imports a wallet from mnemonic words
func ImportFromMnemonic(name string, words []string, password string) (*Wallet, error) {
	mnemonic := ""
	for i, word := range words {
		if i > 0 {
			mnemonic += " "
		}
		mnemonic += word
	}

	// Validate mnemonic
	if !bip39.IsMnemonicValid(mnemonic) {
		return nil, fmt.Errorf("invalid mnemonic phrase")
	}

	// Generate seed
	seed := bip39.NewSeed(mnemonic, password)

	// Derive key
	privateKey, err := crypto.ToECDSA(seed[:32])
	if err != nil {
		return nil, fmt.Errorf("failed to derive key: %w", err)
	}

	publicKey := privateKey.Public().(*ecdsa.PublicKey)
	address := crypto.PubkeyToAddress(*publicKey)

	return &Wallet{
		Name:       name,
		Address:    address,
		PrivateKey: privateKey,
		PublicKey:  publicKey,
		Mnemonic:   mnemonic,
		IsHD:       true,
		Path:       "m/44'/60'/0'/0/0",
		CreatedAt:  time.Now(),
	}, nil
}

// ToMeta returns non-sensitive wallet metadata
func (w *Wallet) ToMeta() *WalletMeta {
	return &WalletMeta{
		Name:      w.Name,
		Address:   w.Address,
		IsHD:      w.IsHD,
		CreatedAt: w.CreatedAt,
	}
}
