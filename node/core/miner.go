package core

import (
	"fmt"
	"time"
)

// Miner bundles a ZPH address with a chain reference.
type Miner struct {
	Address string
	Chain   *Blockchain
}

// NewMiner creates a miner that rewards the given address.
func NewMiner(address string, chain *Blockchain) *Miner {
	return &Miner{Address: address, Chain: chain}
}

// MineBlock bundles pending transactions into a new block and mines it.
//
// BUG FIX: original code built the coinbase as a raw map[string]interface{},
// bypassing NewCoinbase() in transaction.go. This meant the coinbase had no
// TxID computed by computeID() and no Coinbase:true flag set consistently.
// Now we use NewCoinbase() and ToMap() to keep coinbase creation in one place.
func (m *Miner) MineBlock(txs []map[string]interface{}) *Block {
	coinbase := NewCoinbase(m.Address, MiningReward)
	coinbase.Timestamp = time.Now().UnixNano()
	coinbase.TxID = fmt.Sprintf("coinbase-%s-%d", m.Address, coinbase.Timestamp)

	// Coinbase always goes first in the transaction list
	allTxs := append([]map[string]interface{}{coinbase.ToMap()}, txs...)
	return m.Chain.AddBlock(allTxs)
}
