package rpc

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/adavidjulius/zephon-core/node/core"
	"github.com/adavidjulius/zephon-core/node/mining"
	"github.com/adavidjulius/zephon-core/node/p2p"
)

type Server struct {
	bc    *core.Blockchain
	pool  *core.Mempool
	miner *mining.Miner
	p2p   *p2p.Server
	addr  string
}

func NewServer(bc *core.Blockchain, pool *core.Mempool, miner *mining.Miner, p2pServer *p2p.Server, port int) *Server {
	return &Server{bc: bc, pool: pool, miner: miner, p2p: p2pServer, addr: fmt.Sprintf(":%d", port)}
}

func (s *Server) Start() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/status",   s.handleStatus)
	mux.HandleFunc("/blocks",   s.handleGetBlocks)
	mux.HandleFunc("/block/",   s.handleGetBlock)
	mux.HandleFunc("/balance/", s.handleGetBalance)
	mux.HandleFunc("/mempool",  s.handleMempool)
	mux.HandleFunc("/tx/send",  s.handleSendTx)
	mux.HandleFunc("/mine",     s.handleMine)
	fmt.Printf("RPC listening on %s\n", s.addr)
	return http.ListenAndServe(s.addr, withCORS(mux))
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	latest := s.bc.LatestBlock()
	respond(w, map[string]interface{}{
		"chain": "Zephon", "ticker": "ZPH",
		"height": s.bc.Height(), "difficulty": latest.Difficulty,
		"latest_hash": latest.Hash, "mempool_txs": s.pool.Size(),
	})
}

func (s *Server) handleGetBlocks(w http.ResponseWriter, r *http.Request) {
	limit, _  := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 || limit > 50 { limit = 20 }
	height := s.bc.Height()
	start := height - offset - limit
	if start < 0 { start = 0 }
	end := start + limit
	if end > height { end = height }
	blocks := make([]*core.Block, 0, end-start)
	for i := start; i < end; i++ {
		b, err := s.bc.GetBlock(i)
		if err != nil { break }
		blocks = append(blocks, b)
	}
	respond(w, map[string]interface{}{"blocks": blocks, "total": height})
}

func (s *Server) handleGetBlock(w http.ResponseWriter, r *http.Request) {
	index, err := strconv.Atoi(r.URL.Path[len("/block/"):])
	if err != nil { respondError(w, "invalid block index", http.StatusBadRequest); return }
	b, err := s.bc.GetBlock(index)
	if err != nil { respondError(w, err.Error(), http.StatusNotFound); return }
	respond(w, b)
}

func (s *Server) handleGetBalance(w http.ResponseWriter, r *http.Request) {
	address := r.URL.Path[len("/balance/"):]
	if !core.ValidateAddress(address) { respondError(w, "invalid ZPH address", http.StatusBadRequest); return }
	respond(w, map[string]interface{}{"address": address, "balance": s.bc.GetBalance(address), "ticker": "ZPH"})
}

func (s *Server) handleMempool(w http.ResponseWriter, r *http.Request) {
	respond(w, map[string]interface{}{"size": s.pool.Size(), "txs": s.pool.ToMaps()})
}

func (s *Server) handleSendTx(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { respondError(w, "POST required", http.StatusMethodNotAllowed); return }
	var tx core.Transaction
	if err := json.NewDecoder(r.Body).Decode(&tx); err != nil {
		respondError(w, "invalid JSON: "+err.Error(), http.StatusBadRequest); return
	}
	if !tx.IsValid() { respondError(w, "invalid transaction signature", http.StatusBadRequest); return }
	if err := s.pool.Add(&tx); err != nil { respondError(w, err.Error(), http.StatusConflict); return }
	if s.p2p != nil { s.p2p.BroadcastTx(&tx) }
	respond(w, map[string]interface{}{"status": "accepted", "tx_id": tx.TxID})
}

func (s *Server) handleMine(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { respondError(w, "POST required", http.StatusMethodNotAllowed); return }
	block, err := s.miner.MineBlock()
	if err != nil { respondError(w, err.Error(), http.StatusInternalServerError); return }
	if s.p2p != nil { s.p2p.BroadcastBlock(block) }
	respond(w, map[string]interface{}{"status": "mined", "block": block.Summary(), "height": s.bc.Height()})
}

func respond(w http.ResponseWriter, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payload)
}

func respondError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
