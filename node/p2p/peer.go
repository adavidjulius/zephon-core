package p2p

import (
	"encoding/json"
	"fmt"
	"net"
	"time"
)

// Peer represents a single TCP connection to another Zephon node
type Peer struct {
	conn    net.Conn
	Address string
	Height  int
	send    chan Message
	quit    chan struct{}
}

// NewPeer wraps a raw TCP connection into a managed Peer
func NewPeer(conn net.Conn) *Peer {
	return &Peer{
		conn:    conn,
		Address: conn.RemoteAddr().String(),
		send:    make(chan Message, 64),
		quit:    make(chan struct{}),
	}
}

// Start launches the read and write goroutines for this peer
func (p *Peer) Start(onMessage func(*Peer, Message)) {
	go p.writeLoop()
	go p.readLoop(onMessage)
}

// Send queues a message for delivery to this peer
func (p *Peer) Send(msg Message) {
	select {
	case p.send <- msg:
	default:
		fmt.Printf("⚠️  Peer %s send buffer full — dropping message\n", p.Address)
	}
}

// Disconnect cleanly closes the peer connection
func (p *Peer) Disconnect() {
	close(p.quit)
	p.conn.Close()
}

// readLoop decodes incoming JSON messages and passes them to the handler
func (p *Peer) readLoop(onMessage func(*Peer, Message)) {
	decoder := json.NewDecoder(p.conn)
	for {
		var msg Message
		p.conn.SetReadDeadline(time.Now().Add(120 * time.Second))
		if err := decoder.Decode(&msg); err != nil {
			fmt.Printf("🔌  Peer %s disconnected: %v\n", p.Address, err)
			return
		}
		onMessage(p, msg)
	}
}

// writeLoop drains the send channel and encodes messages to the wire
func (p *Peer) writeLoop() {
	encoder := json.NewEncoder(p.conn)
	for {
		select {
		case msg := <-p.send:
			p.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := encoder.Encode(msg); err != nil {
				fmt.Printf("⚠️  Write error to %s: %v\n", p.Address, err)
				return
			}
		case <-p.quit:
			return
		}
	}
}
