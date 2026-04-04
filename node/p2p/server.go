package p2p

import (
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/adavidjulius/zephon-core/node/core"
)

// Server manages all peer connections and chain syncing.
type Server struct {
	mu         sync.RWMutex
	peers      map[string]*Peer
	bc         *core.Blockchain
	pool       *core.Mempool
	listenAddr string
	nodeAddr   string
}

// NewServer creates a P2P server bound to the given address.
func NewServer(listenAddr string, bc *core.Blockchain, pool *core.Mempool) *Server {
	return &Server{
		peers:      make(map[string]*Peer),
		bc:         bc,
		pool:       pool,
		listenAddr: listenAddr,
		nodeAddr:   listenAddr,
	}
}

// Start begins accepting inbound peer connections.
func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.listenAddr)
	if err != nil {
		return fmt.Errorf("p2p.Start: %w", err)
	}
	fmt.Printf("P2P listening on %s\n", s.listenAddr)

	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				continue
			}
			peer := NewPeer(conn)
			s.addPeer(peer)
			peer.Start(s.handleMessage)
			fmt.Printf("Inbound peer connected: %s\n", peer.Address)
			peer.Send(s.versionMsg())
		}
	}()
	return nil
}

// Connect dials an outbound peer and starts the handshake.
func (s *Server) Connect(addr string) error {
	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return fmt.Errorf("connect to %s: %w", addr, err)
	}
	peer := NewPeer(conn)
	s.addPeer(peer)
	peer.Start(s.handleMessage)
	fmt.Printf("Outbound peer connected: %s\n", addr)
	peer.Send(s.versionMsg())
	return nil
}

// BroadcastBlock sends a newly mined block to all connected peers.
func (s *Server) BroadcastBlock(b *core.Block) {
	msg := Message{Type: MsgBlock, Payload: BlockPayload{Block: b}}
	s.broadcast(msg)
}

// BroadcastTx sends a new transaction to all connected peers.
func (s *Server) BroadcastTx(tx *core.Transaction) {
	msg := Message{Type: MsgTx, Payload: TxPayload{Tx: tx}}
	s.broadcast(msg)
}

// PeerCount returns number of connected peers.
func (s *Server) PeerCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.peers)
}

// handleMessage routes incoming messages to the correct handler.
func (s *Server) handleMessage(peer *Peer, msg Message) {
	switch msg.Type {

	case MsgVersion:
		var v VersionPayload
		remarshal(msg.Payload, &v)
		peer.Height = v.Height
		fmt.Printf("Peer %s height: %d\n", peer.Address, v.Height)

		if v.Height > s.bc.Height() {
			peer.Send(Message{
				Type: MsgGetBlocks,
				Payload: GetBlocksPayload{
					FromIndex: s.bc.Height(),
					MaxBlocks: 100,
				},
			})
		}

	case MsgGetBlocks:
		var req GetBlocksPayload
		remarshal(msg.Payload, &req)
		if req.MaxBlocks <= 0 || req.MaxBlocks > 100 {
			req.MaxBlocks = 100
		}
		end := req.FromIndex + req.MaxBlocks
		if end > s.bc.Height() {
			end = s.bc.Height()
		}
		for i := req.FromIndex; i < end; i++ {
			b, err := s.bc.GetBlock(i)
			if err != nil {
				break
			}
			peer.Send(Message{Type: MsgBlock, Payload: BlockPayload{Block: b}})
		}

	case MsgBlock:
		var bp BlockPayload
		remarshal(msg.Payload, &bp)
		if bp.Block == nil {
			return
		}
		// Validate before touching the chain
		latest := s.bc.LatestBlock()
		if int(bp.Block.Index) == s.bc.Height() &&
			bp.Block.IsValid() &&
			bp.Block.PrevHash == latest.Hash {

			// BUG FIX: original code wrote s.bc.Chain = append(...)
			// directly, bypassing the mutex in Blockchain.
			// AppendSyncedBlock() acquires the lock safely.
			s.bc.AppendSyncedBlock(bp.Block)
			fmt.Printf("Synced block #%d from %s\n", bp.Block.Index, peer.Address)
			s.broadcastExcept(Message{Type: MsgBlock, Payload: bp}, peer.Address)
		}

	case MsgTx:
		var tp TxPayload
		remarshal(msg.Payload, &tp)
		if tp.Tx == nil {
			return
		}
		if err := s.pool.Add(tp.Tx); err == nil {
			fmt.Printf("Received tx %s from %s\n", tp.Tx.TxID[:8], peer.Address)
			s.broadcastExcept(Message{Type: MsgTx, Payload: tp}, peer.Address)
		}

	case MsgPing:
		peer.Send(Message{Type: MsgPong, Payload: nil})
	}
}

func (s *Server) addPeer(peer *Peer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.peers[peer.Address] = peer
}

func (s *Server) broadcast(msg Message) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, peer := range s.peers {
		peer.Send(msg)
	}
}

func (s *Server) broadcastExcept(msg Message, excludeAddr string) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for addr, peer := range s.peers {
		if addr != excludeAddr {
			peer.Send(msg)
		}
	}
}

func (s *Server) versionMsg() Message {
	return Message{
		Type: MsgVersion,
		Payload: VersionPayload{
			Version:  "0.2.0",
			Height:   s.bc.Height(),
			NodeAddr: s.nodeAddr,
		},
	}
}

// remarshal re-encodes an interface{} payload into a typed struct.
func remarshal(src interface{}, dst interface{}) {
	b, _ := json.Marshal(src)
	json.Unmarshal(b, dst)
}
