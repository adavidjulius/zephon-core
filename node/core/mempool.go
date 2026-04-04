package core

import (
	"errors"
	"sort"
	"sync"
)

const MaxMempoolSize = 5000

// Mempool holds pending transactions waiting to be mined
type Mempool struct {
	mu      sync.RWMutex
	pending map[string]*Transaction // keyed by TxID
}

// NewMempool creates an empty mempool
func NewMempool() *Mempool {
	return &Mempool{
		pending: make(map[string]*Transaction),
	}
}

// Add validates and inserts a transaction into the mempool
func (m *Mempool) Add(tx *Transaction) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.pending) >= MaxMempoolSize {
		return errors.New("mempool full")
	}
	if _, exists := m.pending[tx.TxID]; exists {
		return errors.New("duplicate transaction")
	}
	if !tx.IsValid() {
		return errors.New("invalid transaction signature")
	}
	if tx.Amount <= 0 {
		return errors.New("amount must be positive")
	}

	m.pending[tx.TxID] = tx
	return nil
}

// GetSorted returns pending txns ordered by fee descending (highest fee mined first)
func (m *Mempool) GetSorted() []*Transaction {
	m.mu.RLock()
	defer m.mu.RUnlock()

	txs := make([]*Transaction, 0, len(m.pending))
	for _, tx := range m.pending {
		txs = append(txs, tx)
	}
	sort.Slice(txs, func(i, j int) bool {
		return txs[i].Fee > txs[j].Fee
	})
	return txs
}

// Flush removes confirmed transactions from the mempool after a block is mined
func (m *Mempool) Flush(confirmedTxIDs []string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, id := range confirmedTxIDs {
		delete(m.pending, id)
	}
}

// Clear empties the entire mempool
func (m *Mempool) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pending = make(map[string]*Transaction)
}

// Size returns number of pending transactions
func (m *Mempool) Size() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.pending)
}

// Get returns a single transaction by ID
func (m *Mempool) Get(txID string) (*Transaction, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	tx, ok := m.pending[txID]
	return tx, ok
}

// All returns all pending transactions as a slice
func (m *Mempool) All() []*Transaction {
	return m.GetSorted()
}
