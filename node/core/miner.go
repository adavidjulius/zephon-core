package core

import (
	"fmt"
	"time"
)

const (
	BlockReward        = 50
	TargetBlockSeconds = 60
	DifficultyAdjust   = 10
)

type Miner struct {
	Address string
	Chain   *Blockchain
}

func NewMiner(address string, chain *Blockchain) *Miner {
	return &Miner{Address: address, Chain: chain}
}

func (m *Miner) MineBlock(txs []map[string]interface{}) *Block {
	coinbase := map[string]interface{}{
		"sender":    "ZEPHON_NETWORK",
		"receiver":  m.Address,
		"amount":    MiningReward,
		"fee":       0.0,
		"coinbase":  true,
		"timestamp": time.Now().UnixNano(),
		"tx_id":     Zephon369Hex([]byte(fmt.Sprintf("coinbase-%s-%d", m.Address, time.Now().UnixNano()))),
	}
	txs = append([]map[string]interface{}{coinbase}, txs...)
	return m.Chain.AddBlock(txs)
}
