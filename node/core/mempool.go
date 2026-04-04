package core

import (
	"errors"
	"sort"
	"sync"
)

const MaxMempoolSize = 5000

// Mempool holds pending transactions waiting to be included in a block.
// Thread-safe — multiple goroutines (RPC, P2P) add transactions concurrently.
type Mempool struct {
	mu  sync.RWMutex
	txs map[string]*Transaction
}

// NewMempool creates an empty mempool.
func NewMempool() *Mempool {
	return &Mempool{
		txs: make(map[string]*Transaction),
	}
}

// Add validates and inserts a transaction into the mempool.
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

// GetSorted returns all pending transactions sorted by fee descending.
// Used by the miner to prioritise high-fee transactions.
// Does NOT remove transactions — call Flush() after mining.
func (mp *Mempool) GetSorted() []*Transaction {
	mp.mu.RLock()
	defer mp.mu.RUnlock()

	txs := make([]*Transaction, 0, len(mp.txs))
	for _, tx := range mp.txs {
		txs = append(txs, tx)
	}
	sort.Slice(txs, func(i, j int) bool {
		return txs[i].Fee > txs[j].Fee
	})
	return txs
}

// Flush removes only the confirmed transaction IDs from the pool.
// Called by the miner after a block is successfully mined.
func (mp *Mempool) Flush(confirmedIDs []string) {
	mp.mu.Lock()
	defer mp.mu.Unlock()
	for _, id := range confirmedIDs {
		delete(mp.txs, id)
	}
}

// FlushAll removes every transaction — used on chain reorg.
func (mp *Mempool) FlushAll() {
	mp.mu.Lock()
	defer mp.mu.Unlock()
	mp.txs = make(map[string]*Transaction)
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
