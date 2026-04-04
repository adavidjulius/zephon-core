package core

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

const (
	MiningReward             = 50.0
	DifficultyAdjustInterval = 10
	TargetBlockTimeSec       = 60
)

// Blockchain is the full chain with thread-safe access.
type Blockchain struct {
	mu         sync.RWMutex
	Chain      []*Block
	Difficulty int
}

// NewBlockchain creates a chain starting from the genesis block.
func NewBlockchain(difficulty int) *Blockchain {
	fmt.Printf("Mining genesis block at difficulty %d...\n", difficulty)
	genesis := GenesisBlock(difficulty)
	fmt.Printf("Genesis: %s\n", genesis.Summary())
	return &Blockchain{
		Chain:      []*Block{genesis},
		Difficulty: difficulty,
	}
}

// Height returns the number of blocks in the chain.
func (bc *Blockchain) Height() int {
	bc.mu.RLock()
	defer bc.mu.RUnlock()
	return len(bc.Chain)
}

// LatestBlock returns the most recent block.
func (bc *Blockchain) LatestBlock() *Block {
	bc.mu.RLock()
	defer bc.mu.RUnlock()
	return bc.Chain[len(bc.Chain)-1]
}

// AddBlock mines and appends a new block with the given transactions.
func (bc *Blockchain) AddBlock(txs []map[string]interface{}) *Block {
	bc.mu.Lock()
	defer bc.mu.Unlock()

	prev := bc.Chain[len(bc.Chain)-1]
	block := NewBlock(uint64(len(bc.Chain)), txs, prev.Hash, bc.Difficulty)
	block.Mine()
	bc.Chain = append(bc.Chain, block)
	bc.adjustDifficultyLocked()
	fmt.Printf("Mined: %s\n", block.Summary())
	return block
}

// AppendSyncedBlock adds a block received from a peer — called by p2p only.
// Caller must have already validated the block before calling this.
func (bc *Blockchain) AppendSyncedBlock(b *Block) {
	bc.mu.Lock()
	defer bc.mu.Unlock()
	bc.Chain = append(bc.Chain, b)
}

// IsValid verifies the entire chain — links, PoW, and merkle roots.
func (bc *Blockchain) IsValid() bool {
	bc.mu.RLock()
	defer bc.mu.RUnlock()
	for i := 1; i < len(bc.Chain); i++ {
		curr := bc.Chain[i]
		prev := bc.Chain[i-1]
		if !curr.IsValid() {
			return false
		}
		if curr.PrevHash != prev.Hash {
			return false
		}
	}
	return true
}

// GetBalance walks all blocks and sums credits minus debits for an address.
// Uses "receiver" JSON key to match Transaction.Receiver field.
func (bc *Blockchain) GetBalance(address string) float64 {
	bc.mu.RLock()
	defer bc.mu.RUnlock()

	var balance float64
	for _, block := range bc.Chain {
		for _, tx := range block.Transactions {
			// JSON unmarshals into map[string]interface{} with lowercase keys
			// because Transaction struct uses json tags: "receiver", "sender"
			if recv, ok := tx["receiver"].(string); ok && recv == address {
				if amt, ok := tx["amount"].(float64); ok {
					balance += amt
				}
			}
			if send, ok := tx["sender"].(string); ok && send == address {
				if amt, ok := tx["amount"].(float64); ok {
					balance -= amt
				}
				if fee, ok := tx["fee"].(float64); ok {
					balance -= fee
				}
			}
		}
	}
	return balance
}

// GetBlock returns a block by index, or error if out of range.
func (bc *Blockchain) GetBlock(index int) (*Block, error) {
	bc.mu.RLock()
	defer bc.mu.RUnlock()
	if index < 0 || index >= len(bc.Chain) {
		return nil, errors.New("block index out of range")
	}
	return bc.Chain[index], nil
}

// GetBlockByHash finds a block by its hash.
func (bc *Blockchain) GetBlockByHash(hash string) (*Block, error) {
	bc.mu.RLock()
	defer bc.mu.RUnlock()
	for _, b := range bc.Chain {
		if b.Hash == hash {
			return b, nil
		}
	}
	return nil, fmt.Errorf("block not found: %s", hash)
}

// adjustDifficultyLocked recalculates difficulty every N blocks.
// MUST be called with bc.mu write-locked already (called from AddBlock).
//
// BUG FIX: original code used:
//   recent[n-DifficultyAdjustInterval-1+DifficultyAdjustInterval].Timestamp
// which simplifies to recent[n-1].Timestamp — always the last element,
// making the elapsed window wrong. Fixed below using explicit indices.
func (bc *Blockchain) adjustDifficultyLocked() {
	n := len(bc.Chain)
	if n%DifficultyAdjustInterval != 0 || n < DifficultyAdjustInterval {
		return
	}

	// Oldest block in the adjustment window
	oldest := bc.Chain[n-DifficultyAdjustInterval]
	// Newest block in the window
	newest := bc.Chain[n-1]

	elapsed := newest.Timestamp - oldest.Timestamp
	elapsedSec := elapsed / int64(time.Second)
	expected := int64(TargetBlockTimeSec * DifficultyAdjustInterval)

	if elapsedSec < expected/2 {
		bc.Difficulty++
		fmt.Printf("Difficulty increased to %d (blocks too fast)\n", bc.Difficulty)
	} else if elapsedSec > expected*2 && bc.Difficulty > 1 {
		bc.Difficulty--
		fmt.Printf("Difficulty decreased to %d (blocks too slow)\n", bc.Difficulty)
	} else {
		fmt.Printf("Difficulty unchanged at %d\n", bc.Difficulty)
	}
}
