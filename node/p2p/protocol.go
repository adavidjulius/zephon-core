package p2p

import "github.com/adavidjulius/zephon-core/node/core"

// MessageType identifies the kind of P2P message
type MessageType string

const (
	MsgVersion   MessageType = "VERSION"    // handshake — share height + version
	MsgGetBlocks MessageType = "GETBLOCKS"  // request blocks from a height
	MsgBlock     MessageType = "BLOCK"      // send a single block
	MsgTx        MessageType = "TX"         // broadcast a transaction
	MsgPing      MessageType = "PING"       // keepalive
	MsgPong      MessageType = "PONG"       // keepalive reply
)

// Message is the envelope for all P2P communication
type Message struct {
	Type    MessageType `json:"type"`
	Payload interface{} `json:"payload"`
}

// VersionPayload is sent on first connect — both peers share their chain state
type VersionPayload struct {
	Version  string `json:"version"`
	Height   int    `json:"height"`
	NodeAddr string `json:"node_addr"`
}

// GetBlocksPayload requests blocks starting from a given index
type GetBlocksPayload struct {
	FromIndex int `json:"from_index"`
	MaxBlocks int `json:"max_blocks"`
}

// BlockPayload wraps a single block for broadcast
type BlockPayload struct {
	Block *core.Block `json:"block"`
}

// TxPayload wraps a transaction for broadcast
type TxPayload struct {
	Tx *core.Transaction `json:"tx"`
}
