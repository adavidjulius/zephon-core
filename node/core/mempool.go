package core

import (
	"errors"
	"sync"
)

const MaxMempoolSize = 5000

// Mempool holds pending transactions waiting to be included in a block.
// It is thread-safe — multiple goroutines (RPC, P2P) add transactions concurrently.
type Mempool struct {
	mu  sync.RWMutex
	txs map[string]*Transaction // keyed by TxID for O(1) dedup
}

// NewMempool creates an empty mempool.
func NewMempool() *Mempool {
	return &Mempool{
		txs: make(map[string]*Transaction),
	}
}

// Add validates and inserts a transaction into the mempool.
// Returns an error if the tx is invalid, a duplicate, or the pool is full.
func (mp *Mempool) Add(tx *Transaction) error {
	if tx == nil {
		return errors.New("mempool: nil transaction")
	}
	if !tx.IsValid() {
		return errors.New("mempool: invalid transaction signature")
	}

	mp.mu.Lock()
	defer mp.mu.Unlock()

	if _, exists := mp.txs[tx.TxID]; exists {
		return errors.New("mempool: duplicate transaction")
	}
	if len(mp.txs) >= MaxMempoolSize {
		return errors.New("mempool: pool is full")
	}

	mp.txs[tx.TxID] = tx
	return nil
}

// Flush removes and returns all transactions currently in the mempool.
// Called by the miner when building a new block.
func (mp *Mempool) Flush() []*Transaction {
	mp.mu.Lock()
	defer mp.mu.Unlock()

	txs := make([]*Transaction, 0, len(mp.txs))
	for _, tx := range mp.txs {
		txs = append(txs, tx)
	}
	mp.txs = make(map[string]*Transaction)
	return txs
}

// ToMaps converts all pending transactions to the map format used by Block.
func (mp *Mempool) ToMaps() []map[string]interface{} {
	mp.mu.RLock()
	defer mp.mu.RUnlock()

	maps := make([]map[string]interface{}, 0, len(mp.txs))
	for _, tx := range mp.txs {
		maps = append(maps, tx.ToMap())
	}
	return maps
}

// Size returns the number of transactions currently in the pool.
func (mp *Mempool) Size() int {
	mp.mu.RLock()
	defer mp.mu.RUnlock()
	return len(mp.txs)
}

// Has returns true if a transaction with the given ID is in the pool.
func (mp *Mempool) Has(txID string) bool {
	mp.mu.RLock()
	defer mp.mu.RUnlock()
	_, ok := mp.txs[txID]
	return ok
}
