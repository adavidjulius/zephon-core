package rpc

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/adavidjulius/zephon-core/node/core"
	"github.com/adavidjulius/zephon-core/node/mining"
)

// Server exposes the Zephon JSON-RPC HTTP API
type Server struct {
	bc      *core.Blockchain
	pool    *core.Mempool
	miner   *mining.Miner
	port    int
}

// NewServer wires up the RPC server
func NewServer(bc *core.Blockchain, pool *core.Mempool, miner *mining.Miner, port int) *Server {
	return &Server{bc: bc, pool: pool, miner: miner, port: port}
}

// Start registers routes and begins listening
func (s *Server) Start() error {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /",                  s.handleIndex)
	mux.HandleFunc("GET /status",            s.handleStatus)
	mux.HandleFunc("GET /blocks",            s.handleBlocks)
	mux.HandleFunc("GET /blocks/{index}",    s.handleBlockByIndex)
	mux.HandleFunc("GET /balance/{address}", s.handleBalance)
	mux.HandleFunc("GET /mempool",           s.handleMempool)
	mux.HandleFunc("POST /tx",               s.handleSubmitTx)
	mux.HandleFunc("POST /mine",             s.handleMine)
	mux.HandleFunc("GET /chain/validate",    s.handleValidate)
	mux.HandleFunc("POST /wallet/new",       s.handleNewWallet)

	addr := fmt.Sprintf(":%d", s.port)
	fmt.Printf("🌐  Zephon RPC listening on http://localhost%s\n", addr)
	return http.ListenAndServe(addr, corsMiddleware(mux))
}

// --- handlers ---

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	respond(w, 200, map[string]interface{}{
		"coin":    "Zephon",
		"ticker":  "ZPH",
		"version": "0.2.0",
		"height":  s.bc.Height(),
	})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	latest := s.bc.LatestBlock()
	respond(w, 200, map[string]interface{}{
		"height":     s.bc.Height(),
		"difficulty": s.bc.Difficulty,
		"latest":     latest.Hash,
		"mempool":    s.pool.Size(),
		"reward":     s.miner.CurrentReward(),
	})
}

func (s *Server) handleBlocks(w http.ResponseWriter, r *http.Request) {
	q     := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 100 { limit = 20 }
	if page < 0 { page = 0 }

	height := s.bc.Height()
	start  := height - (page+1)*limit
	if start < 0 { start = 0 }
	end    := height - page*limit
	if end > height { end = height }

	blocks := make([]*core.Block, 0)
	for i := end - 1; i >= start; i-- {
		b, err := s.bc.GetBlock(i)
		if err != nil { break }
		blocks = append(blocks, b)
	}
	respond(w, 200, map[string]interface{}{
		"blocks": blocks,
		"height": height,
		"page":   page,
		"limit":  limit,
	})
}

func (s *Server) handleBlockByIndex(w http.ResponseWriter, r *http.Request) {
	idx, err := strconv.Atoi(r.PathValue("index"))
	if err != nil {
		respond(w, 400, errMsg("invalid index"))
		return
	}
	b, err := s.bc.GetBlock(idx)
	if err != nil {
		respond(w, 404, errMsg("block not found"))
		return
	}
	respond(w, 200, b)
}

func (s *Server) handleBalance(w http.ResponseWriter, r *http.Request) {
	addr := r.PathValue("address")
	if !core.ValidateAddress(addr) {
		respond(w, 400, errMsg("invalid ZPH address"))
		return
	}
	respond(w, 200, map[string]interface{}{
		"address": addr,
		"balance": s.bc.GetBalance(addr),
	})
}

func (s *Server) handleMempool(w http.ResponseWriter, r *http.Request) {
	txs := s.pool.All()
	respond(w, 200, map[string]interface{}{
		"count":        len(txs),
		"transactions": txs,
	})
}

func (s *Server) handleSubmitTx(w http.ResponseWriter, r *http.Request) {
	var tx core.Transaction
	if err := json.NewDecoder(r.Body).Decode(&tx); err != nil {
		respond(w, 400, errMsg("invalid JSON"))
		return
	}
	tx.TxID = ""  // recompute to prevent spoofing
	if err := s.pool.Add(&tx); err != nil {
		respond(w, 400, errMsg(err.Error()))
		return
	}
	respond(w, 201, map[string]interface{}{"tx_id": tx.TxID, "status": "accepted"})
}

func (s *Server) handleMine(w http.ResponseWriter, r *http.Request) {
	block, err := s.miner.MineBlock()
	if err != nil {
		respond(w, 500, errMsg(err.Error()))
		return
	}
	respond(w, 200, block)
}

func (s *Server) handleValidate(w http.ResponseWriter, r *http.Request) {
	valid := s.bc.IsValid()
	respond(w, 200, map[string]interface{}{
		"valid":  valid,
		"height": s.bc.Height(),
	})
}

func (s *Server) handleNewWallet(w http.ResponseWriter, r *http.Request) {
	wallet, err := core.NewWallet()
	if err != nil {
		respond(w, 500, errMsg(err.Error()))
		return
	}
	respond(w, 201, map[string]interface{}{
		"address":    wallet.Address,
		"public_key": wallet.PublicKeyHex(),
	})
}

// --- helpers ---

func respond(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func errMsg(msg string) map[string]string {
	return map[string]string{"error": msg}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("X-Node", "Zephon/0.2.0")
		next.ServeHTTP(w, r)
	})
}
