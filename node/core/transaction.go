package core

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	"github.com/decred/dcrd/dcrec/secp256k1/v4/ecdsa"
)

// Wallet holds a secp256k1 keypair and a ZPH address
type Wallet struct {
	PrivateKey *secp256k1.PrivateKey
	PublicKey  *secp256k1.PublicKey
	Address    string
}

// NewWallet generates a fresh ECDSA keypair and ZPH address
func NewWallet() (*Wallet, error) {
	privKey, err := secp256k1.GeneratePrivateKey()
	if err != nil {
		return nil, err
	}
	pubKey  := privKey.PubKey()
	address := pubKeyToAddress(pubKey)
	return &Wallet{
		PrivateKey: privKey,
		PublicKey:  pubKey,
		Address:    address,
	}, nil
}

// pubKeyToAddress derives a ZPH address from a public key
// Format: "ZPH" + first 40 hex chars of SHA-256(compressed pubkey)
func pubKeyToAddress(pub *secp256k1.PublicKey) string {
	compressed := pub.SerializeCompressed()
	h := sha256.Sum256(compressed)
	return "ZPH" + hex.EncodeToString(h[:])[:40]
}

// Sign produces an ECDSA signature over data using the wallet's private key
func (w *Wallet) Sign(data string) (string, error) {
	hash := sha256.Sum256([]byte(data))
	sig  := ecdsa.Sign(w.PrivateKey, hash[:])
	return hex.EncodeToString(sig.Serialize()), nil
}

// VerifySignature checks a hex signature against data using a compressed public key hex
func VerifySignature(pubKeyHex, data, sigHex string) bool {
	pubBytes, err := hex.DecodeString(pubKeyHex)
	if err != nil {
		return false
	}
	pub, err := secp256k1.ParsePubKey(pubBytes)
	if err != nil {
		return false
	}
	sigBytes, err := hex.DecodeString(sigHex)
	if err != nil {
		return false
	}
	sig, err := ecdsa.ParseDERSignature(sigBytes)
	if err != nil {
		return false
	}
	hash := sha256.Sum256([]byte(data))
	return sig.Verify(hash[:], pub)
}

// PublicKeyHex returns the compressed public key as a hex string
func (w *Wallet) PublicKeyHex() string {
	return hex.EncodeToString(w.PrivateKey.PubKey().SerializeCompressed())
}

// Transaction represents a ZPH transfer
type Transaction struct {
	TxID      string  `json:"tx_id"`
	Sender    string  `json:"sender"`
	Receiver  string  `json:"receiver"`
	Amount    float64 `json:"amount"`
	Fee       float64 `json:"fee"`
	Timestamp int64   `json:"timestamp"`
	PublicKey string  `json:"public_key"`
	Signature string  `json:"signature"`
	Coinbase  bool    `json:"coinbase"`
}

// NewTransaction creates an unsigned transaction
func NewTransaction(sender, receiver string, amount, fee float64) *Transaction {
	tx := &Transaction{
		Sender:    sender,
		Receiver:  receiver,
		Amount:    amount,
		Fee:       fee,
		Timestamp: time.Now().UnixNano(),
		Coinbase:  false,
	}
	tx.TxID = tx.computeID()
	return tx
}

// NewCoinbase creates a mining reward transaction (no signature needed)
func NewCoinbase(minerAddress string, reward float64) *Transaction {
	tx := &Transaction{
		Sender:    "ZEPHON_NETWORK",
		Receiver:  minerAddress,
		Amount:    reward,
		Fee:       0,
		Timestamp: time.Now().UnixNano(),
		Coinbase:  true,
	}
	tx.TxID = tx.computeID()
	return tx
}

// computeID hashes the core fields to produce a unique tx identifier
func (tx *Transaction) computeID() string {
	raw := fmt.Sprintf("%s|%s|%.8f|%.8f|%d",
		tx.Sender, tx.Receiver, tx.Amount, tx.Fee, tx.Timestamp)
	h := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(h[:])
}

// signData returns the string that gets signed
func (tx *Transaction) signData() string {
	return fmt.Sprintf("%s|%s|%.8f|%.8f",
		tx.Sender, tx.Receiver, tx.Amount, tx.Fee)
}

// Sign attaches an ECDSA signature to the transaction
func (tx *Transaction) Sign(wallet *Wallet) error {
	if tx.Coinbase {
		return errors.New("coinbase transactions are not signed")
	}
	sig, err := wallet.Sign(tx.signData())
	if err != nil {
		return err
	}
	tx.Signature = sig
	tx.PublicKey = wallet.PublicKeyHex()
	return nil
}

// IsValid checks signature validity (coinbase always valid)
func (tx *Transaction) IsValid() bool {
	if tx.Coinbase {
		return true
	}
	if tx.Signature == "" || tx.PublicKey == "" {
		return false
	}
	return VerifySignature(tx.PublicKey, tx.signData(), tx.Signature)
}

// ToMap converts the transaction to a generic map for block storage
func (tx *Transaction) ToMap() map[string]interface{} {
	data, _ := json.Marshal(tx)
	var m map[string]interface{}
	json.Unmarshal(data, &m)
	return m
}

// ignored — keeps rand imported
var _ = rand.Reader

// AddressFromPublicKeyHex derives a ZPH address from a public key hex string
func AddressFromPublicKeyHex(pubHex string) (string, error) {
	b, err := hex.DecodeString(pubHex)
	if err != nil {
		return "", err
	}
	pub, err := secp256k1.ParsePubKey(b)
	if err != nil {
		return "", err
	}
	return pubKeyToAddress(pub), nil
}

// ValidateAddress checks a ZPH address format
func ValidateAddress(address string) bool {
	return strings.HasPrefix(address, "ZPH") && len(address) == 43
}
