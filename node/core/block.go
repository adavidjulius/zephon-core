package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Block is a single block in the Zephon chain
type Block struct {
	Index        uint64                   `json:"index"`
	Timestamp    int64                    `json:"timestamp"`
	Transactions []map[string]interface{} `json:"transactions"`
	PrevHash     string                   `json:"prev_hash"`
	MerkleRoot   string                   `json:"merkle_root"`
	Difficulty   int                      `json:"difficulty"`
	Nonce        uint64                   `json:"nonce"`
	Hash         string                   `json:"hash"`
}

// NewBlock creates a new unmined block
func NewBlock(index uint64, txs []map[string]interface{}, prevHash string, difficulty int) *Block {
	b := &Block{
		Index:        index,
		Timestamp:    time.Now().UnixNano(),
		Transactions: txs,
		PrevHash:     prevHash,
		Difficulty:   difficulty,
		Nonce:        0,
	}
	b.MerkleRoot = b.ComputeMerkleRoot()
	b.Hash = b.ComputeHash()
	return b
}

// ComputeHash produces the SHA-256 fingerprint of this block
func (b *Block) ComputeHash() string {
	record := fmt.Sprintf("%d|%d|%s|%s|%d|%d",
		b.Index, b.Timestamp, b.PrevHash, b.MerkleRoot, b.Difficulty, b.Nonce)
	h := sha256.Sum256([]byte(record))
	return hex.EncodeToString(h[:])
}

// ComputeMerkleRoot builds a single hash representing all transactions
func (b *Block) ComputeMerkleRoot() string {
	if len(b.Transactions) == 0 {
		empty := sha256.Sum256([]byte("empty"))
		return hex.EncodeToString(empty[:])
	}
	hashes := make([][]byte, len(b.Transactions))
	for i, tx := range b.Transactions {
		data, _ := json.Marshal(tx)
		h := sha256.Sum256(data)
		hashes[i] = h[:]
	}
	for len(hashes) > 1 {
		if len(hashes)%2 != 0 {
			hashes = append(hashes, hashes[len(hashes)-1])
		}
		var next [][]byte
		for i := 0; i < len(hashes); i += 2 {
			combined := append(hashes[i], hashes[i+1]...)
			h := sha256.Sum256(combined)
			next = append(next, h[:])
		}
		hashes = next
	}
	return hex.EncodeToString(hashes[0])
}

// Mine runs Proof of Work — increments nonce until hash starts with N zeroes
func (b *Block) Mine() {
	prefix := strings.Repeat("0", b.Difficulty)
	for {
		b.Hash = b.ComputeHash()
		if strings.HasPrefix(b.Hash, prefix) {
			break
		}
		b.Nonce++
	}
}

// IsValid checks PoW, hash integrity, and merkle root consistency
func (b *Block) IsValid() bool {
	prefix := strings.Repeat("0", b.Difficulty)
	return strings.HasPrefix(b.Hash, prefix) &&
		b.Hash == b.ComputeHash() &&
		b.MerkleRoot == b.ComputeMerkleRoot()
}

// Serialize converts the block to JSON bytes for storage or network broadcast
func (b *Block) Serialize() ([]byte, error) {
	return json.Marshal(b)
}

// DeserializeBlock reconstructs a Block from JSON bytes
func DeserializeBlock(data []byte) (*Block, error) {
	var b Block
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, err
	}
	return &b, nil
}

// Summary returns a short log-friendly string
func (b *Block) Summary() string {
	return fmt.Sprintf("Block #%d | %s...%s | Nonce: %d | Txns: %d",
		b.Index,
		b.Hash[:8], b.Hash[len(b.Hash)-4:],
		b.Nonce,
		len(b.Transactions))
}

// GenesisBlock creates the hardcoded first block — fixed timestamp so every node agrees
func GenesisBlock(difficulty int) *Block {
	b := &Block{
		Index:        0,
		Timestamp:    1700000000000000000,
		Transactions: []map[string]interface{}{},
		PrevHash:     strings.Repeat("0", 64),
		Difficulty:   difficulty,
		Nonce:        0,
	}
	b.MerkleRoot = b.ComputeMerkleRoot()
	b.Mine()
	return b
}
