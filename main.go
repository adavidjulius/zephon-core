package main

import (
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/adavidjulius/zephon-core/node/core"
	"github.com/adavidjulius/zephon-core/node/mining"
	"github.com/adavidjulius/zephon-core/node/p2p"
	"github.com/adavidjulius/zephon-core/node/rpc"
	"github.com/adavidjulius/zephon-core/node/storage"
	"github.com/decred/dcrd/dcrec/secp256k1/v4"
)

type walletData struct {
	Address    string `json:"address"`
	PublicKey  string `json:"public_key"`
	PrivateKey string `json:"private_key"`
}

func loadOrCreateWallet(walletFile string) (*core.Wallet, error) {
	if data, err := os.ReadFile(walletFile); err == nil {
		var wd walletData
		if err := json.Unmarshal(data, &wd); err == nil {
			privBytes, err := hex.DecodeString(wd.PrivateKey)
			if err != nil {
				return nil, err
			}
			privKey := secp256k1.PrivKeyFromBytes(privBytes)
			w := &core.Wallet{
				PrivateKey: privKey,
				PublicKey:  privKey.PubKey(),
				Address:    wd.Address,
			}
			fmt.Printf("Loaded miner wallet: %s\n", w.Address)
			return w, nil
		}
	}
	w, err := core.NewWallet()
	if err != nil {
		return nil, err
	}
	wd := walletData{
		Address:    w.Address,
		PublicKey:  hex.EncodeToString(w.PublicKey.SerializeCompressed()),
		PrivateKey: hex.EncodeToString(w.PrivateKey.Serialize()),
	}
	data, _ := json.MarshalIndent(wd, "", "  ")
	os.WriteFile(walletFile, data, 0600)
	fmt.Printf("Created miner wallet: %s\n", w.Address)
	return w, nil
}

func main() {
	rpcPort    := flag.Int("rpc",    8332,                "RPC port")
	p2pPort    := flag.Int("p2p",    8333,                "P2P port")
	dbPath     := flag.String("db",  "./zephon.db",       "LevelDB path")
	walletPath := flag.String("wallet", "miner_wallet.json", "Miner wallet")
	peerAddr   := flag.String("peer", "",                 "Peer address e.g. localhost:8333")
	flag.Parse()

	db, err := storage.Open(*dbPath)
	if err != nil {
		fmt.Println("DB error:", err)
		os.Exit(1)
	}
	defer db.Close()

	bc   := core.NewBlockchain(4)
	pool := core.NewMempool()

	wallet, err := loadOrCreateWallet(*walletPath)
	if err != nil {
		fmt.Println("Wallet error:", err)
		os.Exit(1)
	}

	db.SaveBlock(bc.LatestBlock())
	db.SaveHeight(uint64(bc.Height()))

	p2pServer := p2p.NewServer(fmt.Sprintf(":%d", *p2pPort), bc, pool)
	if err := p2pServer.Start(); err != nil {
		fmt.Println("P2P error:", err)
		os.Exit(1)
	}

	if *peerAddr != "" {
		fmt.Printf("Connecting to peer %s...\n", *peerAddr)
		if err := p2pServer.Connect(*peerAddr); err != nil {
			fmt.Printf("Could not connect to peer: %v\n", err)
		}
	}

	miner  := mining.NewMiner(wallet.Address, bc, pool)
	server := rpc.NewServer(bc, pool, miner, p2pServer, *rpcPort)

	fmt.Printf("Zephon node ready — RPC :%d | P2P :%d\n", *rpcPort, *p2pPort)
	if err := server.Start(); err != nil {
		fmt.Println("RPC error:", err)
	}
}
