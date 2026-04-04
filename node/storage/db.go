package storage

import (
	"encoding/binary"
	"encoding/json"
	"fmt"

	"github.com/adavidjulius/zephon-core/node/core"
	"github.com/syndtr/goleveldb/leveldb"
)

// DB wraps LevelDB for Zephon chain storage
type DB struct {
	ldb *leveldb.DB
}

// Open opens (or creates) the LevelDB at the given path
func Open(path string) (*DB, error) {
	ldb, err := leveldb.OpenFile(path, nil)
	if err != nil {
		return nil, fmt.Errorf("storage.Open: %w", err)
	}
	return &DB{ldb: ldb}, nil
}

// Close shuts down the database
func (db *DB) Close() error {
	return db.ldb.Close()
}

// SaveBlock persists a block under two keys:
//   block:index:<n>  → JSON bytes
//   block:hash:<hash> → index (4 bytes)
func (db *DB) SaveBlock(b *core.Block) error {
	data, err := b.Serialize()
	if err != nil {
		return err
	}

	// key by index
	indexKey := indexKey(b.Index)
	if err := db.ldb.Put(indexKey, data, nil); err != nil {
		return err
	}

	// key by hash → index for quick hash lookups
	hashKey  := hashKey(b.Hash)
	idxBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(idxBytes, b.Index)
	return db.ldb.Put(hashKey, idxBytes, nil)
}

// GetBlockByIndex loads a block by its chain index
func (db *DB) GetBlockByIndex(index uint64) (*core.Block, error) {
	data, err := db.ldb.Get(indexKey(index), nil)
	if err != nil {
		return nil, fmt.Errorf("block #%d not found: %w", index, err)
	}
	return core.DeserializeBlock(data)
}

// GetBlockByHash loads a block by its hash string
func (db *DB) GetBlockByHash(hash string) (*core.Block, error) {
	idxBytes, err := db.ldb.Get(hashKey(hash), nil)
	if err != nil {
		return nil, fmt.Errorf("hash %s not found", hash)
	}
	index := binary.BigEndian.Uint64(idxBytes)
	return db.GetBlockByIndex(index)
}

// SaveHeight stores the current chain height
func (db *DB) SaveHeight(height uint64) error {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, height)
	return db.ldb.Put([]byte("meta:height"), b, nil)
}

// GetHeight retrieves the last saved chain height (0 if none)
func (db *DB) GetHeight() uint64 {
	b, err := db.ldb.Get([]byte("meta:height"), nil)
	if err != nil {
		return 0
	}
	return binary.BigEndian.Uint64(b)
}

// SaveDifficulty stores the current mining difficulty
func (db *DB) SaveDifficulty(diff int) error {
	b, _ := json.Marshal(diff)
	return db.ldb.Put([]byte("meta:difficulty"), b, nil)
}

// GetDifficulty retrieves the stored difficulty (returns defaultVal if none)
func (db *DB) GetDifficulty(defaultVal int) int {
	b, err := db.ldb.Get([]byte("meta:difficulty"), nil)
	if err != nil {
		return defaultVal
	}
	var d int
	json.Unmarshal(b, &d)
	return d
}

// LoadChain reconstructs the entire chain from disk
func (db *DB) LoadChain() ([]*core.Block, error) {
	height := db.GetHeight()
	if height == 0 {
		return nil, nil
	}
	chain := make([]*core.Block, height)
	for i := uint64(0); i < height; i++ {
		b, err := db.GetBlockByIndex(i)
		if err != nil {
			return nil, fmt.Errorf("LoadChain: missing block #%d: %w", i, err)
		}
		chain[i] = b
	}
	return chain, nil
}

// --- key helpers ---

func indexKey(index uint64) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, index)
	return append([]byte("block:index:"), b...)
}

func hashKey(hash string) []byte {
	return append([]byte("block:hash:"), []byte(hash)...)
}
