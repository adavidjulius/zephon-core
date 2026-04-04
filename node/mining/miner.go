package mining

import (
	"fmt"
	"time"

	"github.com/adavidjulius/zephon-core/node/core"
)

// Miner bundles a miner address with the chain and mempool it mines against
type Miner struct {
	Address    string
	Blockchain *core.Blockchain
	Mempool    *core.Mempool
}

// NewMiner creates a miner targeting a given address
func NewMiner(address string, bc *core.Blockchain, pool *core.Mempool) *Miner {
	return &Miner{
		Address:    address,
		Blockchain: bc,
		Mempool:    pool,
	}
}

// MineBlock collects pending txns, prepends a coinbase reward, mines and appends the block
func (m *Miner) MineBlock() (*core.Block, error) {
	start := time.Now()

	// Build coinbase reward transaction
	reward  := m.CurrentReward()
	coinbase := core.NewCoinbase(m.Address, reward)

	// Collect pending txns (fee-sorted, up to 500 per block)
	pending := m.Mempool.GetSorted()
	if len(pending) > 500 {
		pending = pending[:500]
	}

	// Build tx map slice — coinbase first
	txMaps := []map[string]interface{}{coinbase.ToMap()}
	confirmedIDs := []string{}

	for _, tx := range pending {
		txMaps = append(txMaps, tx.ToMap())
		confirmedIDs = append(confirmedIDs, tx.TxID)
	}

	// Mine the block
	block := m.Blockchain.AddBlock(txMaps)

	// Flush confirmed txns from mempool
	m.Mempool.Flush(confirmedIDs)

	elapsed := time.Since(start)
	fmt.Printf("⛏  Mined block #%d in %s | Reward: %.2f ZPH | Txns: %d\n",
		block.Index, elapsed.Round(time.Millisecond), reward, len(txMaps))

	return block, nil
}

// CurrentReward returns the mining reward (halves every 210,000 blocks like Bitcoin)
func (m *Miner) CurrentReward() float64 {
	height   := m.Blockchain.Height()
	halvings := height / 210000
	reward   := core.MiningReward
	for i := 0; i < halvings; i++ {
		reward /= 2
	}
	return reward
}
