package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
)

// ── UTXO primitives ───────────────────────────────────────────────────────────

// OutPoint uniquely identifies a specific output inside a transaction.
// It is the canonical way to reference a coin in the UTXO model.
type OutPoint struct {
	TxID  string `json:"tx_id"` // hash of the transaction that created this output
	Index uint32 `json:"index"` // position of this output within that transaction
}

func (o OutPoint) String() string {
	return fmt.Sprintf("%s:%d", o.TxID, o.Index)
}

// TxOutput is a single output in a transaction — an amount locked to an address.
// Once created, an output is either UNSPENT (in the UTXO set) or SPENT (consumed
// as an input in a later transaction).
type TxOutput struct {
	Amount    float64 `json:"amount"`    // ZPH value of this output
	Address   string  `json:"address"`   // ZPH address that can spend this output
	OutPoint  OutPoint `json:"outpoint"` // where this output lives (set after tx is mined)
}

// TxInput references a previously unspent output and authorises spending it.
// The signature proves the spender owns the private key for the output's address.
type TxInput struct {
	PrevOut   OutPoint `json:"prev_out"`   // the UTXO being consumed
	Signature string   `json:"signature"`  // ECDSA signature authorising the spend
	PublicKey string   `json:"public_key"` // compressed secp256k1 public key
}

// IsCoinbase returns true if this input is a coinbase (block reward) input.
// Coinbase inputs have a zeroed PrevOut — no previous output to reference.
func (in *TxInput) IsCoinbase() bool {
	return in.PrevOut.TxID == "" || in.PrevOut.TxID == "0000000000000000000000000000000000000000000000000000000000000000"
}

// ── Transaction (UTXO version) ────────────────────────────────────────────────

// UTXOTransaction is the production transaction structure using the UTXO model.
// It replaces the simple sender/receiver/amount model with explicit inputs and outputs.
//
// A valid non-coinbase transaction must satisfy:
//   sum(inputs.Amount) >= sum(outputs.Amount)
//   difference = miner fee (implicitly claimed by coinbase output)
//
// For coinbase transactions:
//   inputs = [CoinbaseInput]  (no previous output)
//   outputs = [MinerReward]
type UTXOTransaction struct {
	TxID      string      `json:"tx_id"`
	Inputs    []TxInput   `json:"inputs"`
	Outputs   []TxOutput  `json:"outputs"`
	Timestamp int64       `json:"timestamp"`
	Coinbase  bool        `json:"coinbase"`
}

// computeTxID hashes the transaction content to produce a unique ID.
func (tx *UTXOTransaction) computeTxID() string {
	data := struct {
		Inputs    []TxInput  `json:"inputs"`
		Outputs   []TxOutput `json:"outputs"`
		Timestamp int64      `json:"timestamp"`
	}{tx.Inputs, tx.Outputs, tx.Timestamp}
	raw, _ := json.Marshal(data)
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:])
}

// SignData returns the canonical string that inputs must sign.
// Covers all outputs to prevent output tampering after signing.
func (tx *UTXOTransaction) SignData() string {
	out, _ := json.Marshal(tx.Outputs)
	return fmt.Sprintf("%v|%s|%d", tx.Inputs[0].PrevOut, string(out), tx.Timestamp)
}

// TotalOut returns the sum of all output amounts.
func (tx *UTXOTransaction) TotalOut() float64 {
	var total float64
	for _, out := range tx.Outputs {
		total += out.Amount
	}
	return total
}

// ToMap converts to the generic map format used by Block.Transactions.
// This preserves compatibility with the existing block storage layer.
func (tx *UTXOTransaction) ToMap() map[string]interface{} {
	data, _ := json.Marshal(tx)
	var m map[string]interface{}
	json.Unmarshal(data, &m)
	return m
}

// ── UTXO Set ──────────────────────────────────────────────────────────────────

// UTXOSet is the in-memory database of all unspent transaction outputs.
// It is the authoritative source of truth for balances and spending eligibility.
//
// Bitcoin maintains this set on disk (chainstate). Zephon keeps it in memory
// (backed by LevelDB in the storage layer) for Phase 1.
//
// Key insight: instead of walking the entire chain to compute a balance,
// we maintain this set incrementally — adding outputs when a block is connected,
// removing them when they are spent.
type UTXOSet struct {
	mu   sync.RWMutex
	utxo map[string]*TxOutput // key = OutPoint.String()
}

// NewUTXOSet creates an empty UTXO set.
func NewUTXOSet() *UTXOSet {
	return &UTXOSet{
		utxo: make(map[string]*TxOutput),
	}
}

// Add inserts a new unspent output into the set.
// Called when a block is connected and its transactions are processed.
func (us *UTXOSet) Add(out *TxOutput) {
	us.mu.Lock()
	defer us.mu.Unlock()
	us.utxo[out.OutPoint.String()] = out
}

// Spend removes an output from the set (marks it as spent).
// Returns an error if the output doesn't exist — prevents double-spend.
func (us *UTXOSet) Spend(point OutPoint) (*TxOutput, error) {
	us.mu.Lock()
	defer us.mu.Unlock()
	key := point.String()
	out, exists := us.utxo[key]
	if !exists {
		return nil, fmt.Errorf("UTXO not found or already spent: %s", key)
	}
	delete(us.utxo, key)
	return out, nil
}

// Get returns a UTXO without removing it.
func (us *UTXOSet) Get(point OutPoint) (*TxOutput, bool) {
	us.mu.RLock()
	defer us.mu.RUnlock()
	out, ok := us.utxo[point.String()]
	return out, ok
}

// Has returns true if the outpoint exists in the set.
func (us *UTXOSet) Has(point OutPoint) bool {
	us.mu.RLock()
	defer us.mu.RUnlock()
	_, ok := us.utxo[point.String()]
	return ok
}

// GetBalance returns the total unspent balance for a ZPH address.
// O(n) over the UTXO set — in production this uses an address index.
func (us *UTXOSet) GetBalance(address string) float64 {
	us.mu.RLock()
	defer us.mu.RUnlock()
	var balance float64
	for _, out := range us.utxo {
		if out.Address == address {
			balance += out.Amount
		}
	}
	return balance
}

// GetUTXOsForAddress returns all unspent outputs belonging to an address.
// Used by the wallet to select inputs when building a transaction.
func (us *UTXOSet) GetUTXOsForAddress(address string) []*TxOutput {
	us.mu.RLock()
	defer us.mu.RUnlock()
	var outs []*TxOutput
	for _, out := range us.utxo {
		if out.Address == address {
			outs = append(outs, out)
		}
	}
	return outs
}

// Size returns the number of unspent outputs in the set.
func (us *UTXOSet) Size() int {
	us.mu.RLock()
	defer us.mu.RUnlock()
	return len(us.utxo)
}

// ApplyBlock processes a block — removes spent outputs, adds new ones.
// This is the core UTXO state transition. Called every time a block is added.
func (us *UTXOSet) ApplyBlock(txs []map[string]interface{}) error {
	// First pass: collect all inputs being spent in this block
	// We do this before adding new outputs to prevent intra-block
	// double-spends while allowing a tx to spend another tx in same block
	type spendRecord struct {
		point OutPoint
		txIdx int
	}
	var spends []spendRecord

	for txIdx, txMap := range txs {
		// Parse inputs
		inputsRaw, _ := json.Marshal(txMap["inputs"])
		var inputs []TxInput
		if err := json.Unmarshal(inputsRaw, &inputs); err != nil {
			continue
		}
		for _, in := range inputs {
			if !in.IsCoinbase() {
				spends = append(spends, spendRecord{in.PrevOut, txIdx})
			}
		}
	}

	// Check all inputs exist AND detect intra-block double spends atomically.
	// We track seen outpoints in this block — if the same UTXO appears twice
	// across different transactions in the same block, that is a double spend.
	us.mu.RLock()
	seenInBlock := make(map[string]bool)
	for _, s := range spends {
		key := s.point.String()
		if seenInBlock[key] {
			us.mu.RUnlock()
			return fmt.Errorf("intra-block double-spend detected: %s", s.point)
		}
		seenInBlock[key] = true
		if _, ok := us.utxo[key]; !ok {
			us.mu.RUnlock()
			return fmt.Errorf("double-spend or missing UTXO: %s", s.point)
		}
	}
	us.mu.RUnlock()

	// Second pass: apply state changes
	us.mu.Lock()
	defer us.mu.Unlock()

	// Remove spent outputs
	for _, s := range spends {
		delete(us.utxo, s.point.String())
	}

	// Add new outputs from all transactions
	for _, txMap := range txs {
		txID, _ := txMap["tx_id"].(string)
		outputsRaw, _ := json.Marshal(txMap["outputs"])
		var outputs []TxOutput
		if err := json.Unmarshal(outputsRaw, &outputs); err != nil {
			continue
		}
		for i := range outputs {
			outputs[i].OutPoint = OutPoint{TxID: txID, Index: uint32(i)}
			key := outputs[i].OutPoint.String()
			us.utxo[key] = &outputs[i]
		}
	}

	return nil
}

// RollbackBlock reverses a block — re-adds spent outputs, removes new ones.
// Used during chain reorganisation when a block is disconnected.
func (us *UTXOSet) RollbackBlock(txs []map[string]interface{}, spentOutputs map[string]*TxOutput) error {
	us.mu.Lock()
	defer us.mu.Unlock()

	// Remove outputs created by this block
	for _, txMap := range txs {
		txID, _ := txMap["tx_id"].(string)
		outputsRaw, _ := json.Marshal(txMap["outputs"])
		var outputs []TxOutput
		json.Unmarshal(outputsRaw, &outputs)
		for i := range outputs {
			key := OutPoint{TxID: txID, Index: uint32(i)}.String()
			delete(us.utxo, key)
		}
	}

	// Restore outputs that were spent by this block
	for key, out := range spentOutputs {
		us.utxo[key] = out
	}

	return nil
}

// ── Transaction builder ───────────────────────────────────────────────────────

// BuildTransaction constructs a signed UTXO transaction.
// It selects enough UTXOs from the sender to cover amount + fee,
// creates a change output back to the sender if needed.
func BuildTransaction(
	utxoSet *UTXOSet,
	senderAddress string,
	recipientAddress string,
	amount float64,
	fee float64,
	signFn func(data string) (sig string, pubkey string, err error),
	timestamp int64,
) (*UTXOTransaction, error) {
	if amount <= 0 {
		return nil, errors.New("amount must be positive")
	}
	if fee < 0 {
		return nil, errors.New("fee cannot be negative")
	}

	need := amount + fee

	// Select UTXOs — simple largest-first coin selection
	available := utxoSet.GetUTXOsForAddress(senderAddress)
	if len(available) == 0 {
		return nil, errors.New("no UTXOs available for address")
	}

	var selected []*TxOutput
	var total float64
	for _, u := range available {
		selected = append(selected, u)
		total += u.Amount
		if total >= need {
			break
		}
	}

	if total < need {
		return nil, fmt.Errorf("insufficient balance: have %.8f ZPH, need %.8f ZPH", total, need)
	}

	// Build inputs
	inputs := make([]TxInput, len(selected))
	for i, u := range selected {
		inputs[i] = TxInput{PrevOut: u.OutPoint}
	}

	// Build outputs
	outputs := []TxOutput{
		{Amount: amount, Address: recipientAddress},
	}
	change := total - need
	if change > 0.00000001 { // dust threshold
		outputs = append(outputs, TxOutput{Amount: change, Address: senderAddress})
	}

	tx := &UTXOTransaction{
		Inputs:    inputs,
		Outputs:   outputs,
		Timestamp: timestamp,
		Coinbase:  false,
	}
	tx.TxID = tx.computeTxID()

	// Sign each input
	signData := tx.SignData()
	for i := range tx.Inputs {
		sig, pubkey, err := signFn(signData)
		if err != nil {
			return nil, fmt.Errorf("signing input %d: %w", i, err)
		}
		tx.Inputs[i].Signature = sig
		tx.Inputs[i].PublicKey = pubkey
	}

	return tx, nil
}

// NewCoinbaseUTXO creates a coinbase transaction that pays the miner.
// Coinbase transactions have no inputs (they create new ZPH from nothing).
func NewCoinbaseUTXO(minerAddress string, reward float64, timestamp int64) *UTXOTransaction {
	coinbaseIn := TxInput{
		PrevOut: OutPoint{
			TxID:  "0000000000000000000000000000000000000000000000000000000000000000",
			Index: 0xFFFFFFFF,
		},
	}
	out := TxOutput{
		Amount:  reward,
		Address: minerAddress,
	}
	tx := &UTXOTransaction{
		Inputs:    []TxInput{coinbaseIn},
		Outputs:   []TxOutput{out},
		Timestamp: timestamp,
		Coinbase:  true,
	}
	tx.TxID = tx.computeTxID()
	return tx
}
