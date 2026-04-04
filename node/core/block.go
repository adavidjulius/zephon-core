package core

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Block is a single block in the Zephon (ZPH) chain.
type Block struct {
	Index        uint64                   `json:"index"`
	Timestamp    int64                    `json:"timestamp"`
	Transactions []map[string]interface{} `json:"transactions"`
	PrevHash     string                   `json:"prev_hash"`
	MerkleRoot   string                   `json:"merkle_root"`
	Difficulty   int                      `json:"difficulty"`
	Nonce        uint64                   `json:"nonce"`
	Hash         string                   `json:"hash"`
	HashAlgo     string                   `json:"hash_algo"`
}

// NewBlock creates an unmined block — call Mine() after to satisfy PoW.
func NewBlock(index uint64, txs []map[string]interface{}, prevHash string, difficulty int) *Block {
	b := &Block{
		Index:        index,
		Timestamp:    time.Now().UnixNano(),
		Transactions: txs,
		PrevHash:     prevHash,
		Difficulty:   difficulty,
		Nonce:        0,
		HashAlgo:     "Zephon-369",
	}
	b.MerkleRoot = b.ComputeMerkleRoot()
	b.Hash = b.ComputeHash()
	return b
}

// ComputeHash produces the Zephon-369 hash of this block's header fields.
func (b *Block) ComputeHash() string {
	record := fmt.Sprintf("%d|%d|%s|%s|%d|%d",
		b.Index, b.Timestamp, b.PrevHash, b.MerkleRoot, b.Difficulty, b.Nonce)
	return Zephon369Hex([]byte(record))
}

// ComputeMerkleRoot builds a Merkle tree from all transactions using Zephon-369.
// Empty block → hash of the string "empty".
func (b *Block) ComputeMerkleRoot() string {
	if len(b.Transactions) == 0 {
		return Zephon369Hex([]byte("empty"))
	}

	// Leaf nodes — hash each transaction
	hashes := make([]Zephon369Digest, len(b.Transactions))
	for i, tx := range b.Transactions {
		data, _ := json.Marshal(tx)
		hashes[i] = Zephon369(data)
	}

	// Walk up the tree — combine pairs until one root remains
	for len(hashes) > 1 {
		if len(hashes)%2 != 0 {
			hashes = append(hashes, hashes[len(hashes)-1]) // duplicate last if odd
		}
		next := make([]Zephon369Digest, len(hashes)/2)
		for i := 0; i < len(hashes); i += 2 {
			combined := append(hashes[i][:], hashes[i+1][:]...)
			next[i/2] = Zephon369(combined)
		}
		hashes = next
	}

	root := hashes[0]
	return hex.EncodeToString(root[:46]) + fmt.Sprintf("%d", root[46])
}

// Mine increments the nonce until the block hash satisfies PoW difficulty.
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

// IsValid checks PoW, hash integrity, and merkle root integrity.
func (b *Block) IsValid() bool {
	prefix := strings.Repeat("0", b.Difficulty)
	return strings.HasPrefix(b.Hash, prefix) &&
		b.Hash == b.ComputeHash() &&
		b.MerkleRoot == b.ComputeMerkleRoot()
}

// Serialize encodes the block to JSON bytes for storage.
func (b *Block) Serialize() ([]byte, error) {
	return json.Marshal(b)
}

// DeserializeBlock reconstructs a Block from JSON bytes.
func DeserializeBlock(data []byte) (*Block, error) {
	var b Block
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, err
	}
	return &b, nil
}

// Summary returns a short human-readable description of the block.
func (b *Block) Summary() string {
	return fmt.Sprintf("Block #%d | %s...%s | Nonce: %d | Txns: %d",
		b.Index,
		b.Hash[:8], b.Hash[len(b.Hash)-4:],
		b.Nonce,
		len(b.Transactions))
}

// GenesisBlock creates the hardcoded first block of the Zephon chain.
// PrevHash is 93 zeroes to match Zephon-369's 93-char hex output length.
func GenesisBlock(difficulty int) *Block {
	b := &Block{
		Index:        0,
		Timestamp:    1700000000000000000,
		Transactions: []map[string]interface{}{},
		PrevHash:     strings.Repeat("0", 93),
		Difficulty:   difficulty,
		Nonce:        0,
		HashAlgo:     "Zephon-369",
	}
	b.MerkleRoot = b.ComputeMerkleRoot()
	b.Mine()
	return b
}
