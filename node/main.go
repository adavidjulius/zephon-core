package main

import (
	"fmt"
	"os"

	"github.com/adavidjulius/zephon-core/node/core"
	"github.com/adavidjulius/zephon-core/node/mining"
	"github.com/adavidjulius/zephon-core/node/p2p"
	"github.com/adavidjulius/zephon-core/node/rpc"
	"github.com/adavidjulius/zephon-core/node/storage"
)

func main() {
	db, err := storage.Open("./zephon.db")
	if err != nil {
		fmt.Println("❌ DB error:", err)
		os.Exit(1)
	}
	defer db.Close()

	bc     := core.NewBlockchain(4)
	pool   := core.NewMempool()
	wallet, _ := core.NewWallet()

	db.SaveBlock(bc.LatestBlock())
	db.SaveHeight(uint64(bc.Height()))

	fmt.Printf("⛏  Miner: %s\n", wallet.Address)

	// Start P2P server on port 8333 (like Bitcoin!)
	p2pServer := p2p.NewServer(":8333", bc, pool)
	if err := p2pServer.Start(); err != nil {
		fmt.Println("❌ P2P error:", err)
		os.Exit(1)
	}

	// Start JSON-RPC on port 8332
	miner  := mining.NewMiner(wallet.Address, bc, pool)
	server := rpc.NewServer(bc, pool, miner, 8332)

	fmt.Println("🚀  Zephon node ready — RPC :8332 | P2P :8333")
	if err := server.Start(); err != nil {
		fmt.Println("❌ RPC error:", err)
	}
}
