package core

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/blake2b"
	"golang.org/x/crypto/sha3"
)

// ── Zephon-369: 369-bit hash (SHA3-512 + BLAKE2b-512 + XOR) ──────────────────
func Zephon369(data []byte) []byte {
	h1 := sha3.New512()
	h1.Write(data)
	r1 := h1.Sum(nil)
	h2, err := blake2b.New512(r1[:32])
	if err != nil {
		h2 = sha3.New512()
	}
	h2.Write(data)
	r2 := h2.Sum(nil)
	mixed := make([]byte, 64)
	for i := 0; i < 64; i++ {
		mixed[i] = r1[i] ^ r2[i]
	}
	digest := make([]byte, 47)
	copy(digest[:46], mixed[:46])
	digest[46] = (mixed[46] >> 7) & 0x01
	return digest
}

func Zephon369Hex(data []byte) string {
	d := Zephon369(data)
	return hex.EncodeToString(d[:46]) + fmt.Sprintf("%d", d[46])
}

// ── Block ─────────────────────────────────────────────────────────────────────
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

// ComputeHash — uses Zephon-369
func (b *Block) ComputeHash() string {
	record := fmt.Sprintf("%d|%d|%s|%s|%d|%d",
		b.Index, b.Timestamp, b.PrevHash, b.MerkleRoot, b.Difficulty, b.Nonce)
	return Zephon369Hex([]byte(record))
}

// ComputeMerkleRoot — uses Zephon-369
func (b *Block) ComputeMerkleRoot() string {
	if len(b.Transactions) == 0 {
		return Zephon369Hex([]byte("empty"))
	}
	hashes := make([][]byte, len(b.Transactions))
	for i, tx := range b.Transactions {
		data, _ := json.Marshal(tx)
		hashes[i] = Zephon369(data)
	}
	for len(hashes) > 1 {
		if len(hashes)%2 != 0 {
			hashes = append(hashes, hashes[len(hashes)-1])
		}
		var next [][]byte
		for i := 0; i < len(hashes); i += 2 {
			combined := append(hashes[i], hashes[i+1]...)
			next = append(next, Zephon369(combined))
		}
		hashes = next
	}
	return hex.EncodeToString(hashes[0][:46]) + fmt.Sprintf("%d", hashes[0][46])
}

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

func (b *Block) IsValid() bool {
	prefix := strings.Repeat("0", b.Difficulty)
	return strings.HasPrefix(b.Hash, prefix) &&
		b.Hash == b.ComputeHash() &&
		b.MerkleRoot == b.ComputeMerkleRoot()
}

func (b *Block) Serialize() ([]byte, error) {
	return json.Marshal(b)
}

func DeserializeBlock(data []byte) (*Block, error) {
	var b Block
	if err := json.Unmarshal(data, &b); err != nil {
		return nil, err
	}
	return &b, nil
}

func (b *Block) Summary() string {
	return fmt.Sprintf("Block #%d | %s...%s | Nonce: %d | Txns: %d",
		b.Index,
		b.Hash[:8], b.Hash[len(b.Hash)-4:],
		b.Nonce,
		len(b.Transactions))
}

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
