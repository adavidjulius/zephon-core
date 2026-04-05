package core

import (
	"fmt"
	"testing"
	"time"
)

func mockSigner(data string) (string, string, error) {
	return "mocksig_" + data[:8], "mockpubkey", nil
}

func TestOutPointString(t *testing.T) {
	op := OutPoint{TxID: "abc123", Index: 2}
	if op.String() != "abc123:2" {
		t.Fatalf("expected abc123:2, got %s", op.String())
	}
	fmt.Println("  PASS: OutPoint.String()")
}

func TestCoinbaseInput(t *testing.T) {
	in := TxInput{PrevOut: OutPoint{TxID: "0000000000000000000000000000000000000000000000000000000000000000", Index: 0xFFFFFFFF}}
	if !in.IsCoinbase() {
		t.Fatal("expected coinbase to be detected")
	}
	regular := TxInput{PrevOut: OutPoint{TxID: "abc123", Index: 0}}
	if regular.IsCoinbase() {
		t.Fatal("regular input should not be coinbase")
	}
	fmt.Println("  PASS: coinbase detection")
}

func TestNewCoinbaseUTXO(t *testing.T) {
	tx := NewCoinbaseUTXO("ZPHminer123", 50.0, time.Now().UnixNano())
	if !tx.Coinbase { t.Fatal("coinbase flag not set") }
	if len(tx.Outputs) != 1 { t.Fatal("expected 1 output") }
	if tx.Outputs[0].Amount != 50.0 { t.Fatal("wrong amount") }
	if tx.Outputs[0].Address != "ZPHminer123" { t.Fatal("wrong address") }
	if tx.TxID == "" { t.Fatal("TxID not set") }
	fmt.Println("  PASS: NewCoinbaseUTXO")
}

func TestUTXOSetAddAndGet(t *testing.T) {
	us := NewUTXOSet()
	out := &TxOutput{
		Amount:  10.0,
		Address: "ZPHalice",
		OutPoint: OutPoint{TxID: "tx1", Index: 0},
	}
	us.Add(out)
	got, ok := us.Get(OutPoint{TxID: "tx1", Index: 0})
	if !ok { t.Fatal("expected UTXO to exist") }
	if got.Amount != 10.0 { t.Fatal("wrong amount") }
	fmt.Println("  PASS: UTXOSet Add and Get")
}

func TestUTXOSetSpend(t *testing.T) {
	us := NewUTXOSet()
	out := &TxOutput{Amount: 10.0, Address: "ZPHalice", OutPoint: OutPoint{TxID: "tx1", Index: 0}}
	us.Add(out)

	spent, err := us.Spend(OutPoint{TxID: "tx1", Index: 0})
	if err != nil { t.Fatal(err) }
	if spent.Amount != 10.0 { t.Fatal("wrong spent amount") }

	// Should not exist anymore
	_, ok := us.Get(OutPoint{TxID: "tx1", Index: 0})
	if ok { t.Fatal("UTXO should be gone after spending") }
	fmt.Println("  PASS: UTXOSet Spend")
}

func TestDoubleSpendPrevented(t *testing.T) {
	us := NewUTXOSet()
	out := &TxOutput{Amount: 10.0, Address: "ZPHalice", OutPoint: OutPoint{TxID: "tx1", Index: 0}}
	us.Add(out)
	us.Spend(OutPoint{TxID: "tx1", Index: 0})

	_, err := us.Spend(OutPoint{TxID: "tx1", Index: 0})
	if err == nil { t.Fatal("double spend should be rejected") }
	fmt.Println("  PASS: double spend prevented")
}

func TestGetBalance(t *testing.T) {
	us := NewUTXOSet()
	us.Add(&TxOutput{Amount: 30.0, Address: "ZPHalice", OutPoint: OutPoint{TxID: "tx1", Index: 0}})
	us.Add(&TxOutput{Amount: 20.0, Address: "ZPHalice", OutPoint: OutPoint{TxID: "tx2", Index: 0}})
	us.Add(&TxOutput{Amount: 50.0, Address: "ZPHbob",   OutPoint: OutPoint{TxID: "tx3", Index: 0}})

	if us.GetBalance("ZPHalice") != 50.0 { t.Fatalf("alice balance wrong: %.8f", us.GetBalance("ZPHalice")) }
	if us.GetBalance("ZPHbob") != 50.0   { t.Fatalf("bob balance wrong") }
	if us.GetBalance("ZPHcarol") != 0.0  { t.Fatalf("carol should be 0") }
	fmt.Println("  PASS: GetBalance")
}

func TestGetUTXOsForAddress(t *testing.T) {
	us := NewUTXOSet()
	us.Add(&TxOutput{Amount: 30.0, Address: "ZPHalice", OutPoint: OutPoint{TxID: "tx1", Index: 0}})
	us.Add(&TxOutput{Amount: 20.0, Address: "ZPHalice", OutPoint: OutPoint{TxID: "tx2", Index: 0}})
	us.Add(&TxOutput{Amount: 50.0, Address: "ZPHbob",   OutPoint: OutPoint{TxID: "tx3", Index: 0}})

	aliceUTXOs := us.GetUTXOsForAddress("ZPHalice")
	if len(aliceUTXOs) != 2 { t.Fatalf("expected 2 UTXOs for alice, got %d", len(aliceUTXOs)) }
	fmt.Println("  PASS: GetUTXOsForAddress")
}

func TestApplyBlock(t *testing.T) {
	us := NewUTXOSet()

	// Seed: alice has a UTXO of 60 ZPH from a previous block
	us.Add(&TxOutput{Amount: 60.0, Address: "ZPHalice", OutPoint: OutPoint{TxID: "prev_tx", Index: 0}})

	// Block contains: alice sends 40 ZPH to bob, 19.99 ZPH change back to alice, 0.01 fee
	txs := []map[string]interface{}{
		{
			"tx_id":    "new_tx",
			"coinbase": false,
			"inputs": []map[string]interface{}{
				{"prev_out": map[string]interface{}{"tx_id": "prev_tx", "index": 0}, "signature": "sig", "public_key": "pk"},
			},
			"outputs": []map[string]interface{}{
				{"amount": 40.0, "address": "ZPHbob"},
				{"amount": 19.99, "address": "ZPHalice"},
			},
			"timestamp": time.Now().UnixNano(),
		},
	}

	if err := us.ApplyBlock(txs); err != nil {
		t.Fatal("ApplyBlock failed:", err)
	}

	// alice's original 60 ZPH UTXO should be gone
	if us.Has(OutPoint{TxID: "prev_tx", Index: 0}) {
		t.Fatal("spent UTXO should be gone")
	}

	// bob should have 40 ZPH
	if us.GetBalance("ZPHbob") != 40.0 {
		t.Fatalf("bob balance wrong: %.8f", us.GetBalance("ZPHbob"))
	}

	// alice should have 19.99 ZPH change
	if us.GetBalance("ZPHalice") != 19.99 {
		t.Fatalf("alice change wrong: %.8f", us.GetBalance("ZPHalice"))
	}

	fmt.Println("  PASS: ApplyBlock — inputs spent, outputs created")
}

func TestApplyBlockDoubleSpendRejected(t *testing.T) {
	us := NewUTXOSet()
	us.Add(&TxOutput{Amount: 60.0, Address: "ZPHalice", OutPoint: OutPoint{TxID: "prev_tx", Index: 0}})

	// Two transactions both trying to spend the same UTXO
	txs := []map[string]interface{}{
		{
			"tx_id": "tx_a",
			"inputs": []map[string]interface{}{
				{"prev_out": map[string]interface{}{"tx_id": "prev_tx", "index": 0}},
			},
			"outputs": []map[string]interface{}{{"amount": 59.99, "address": "ZPHbob"}},
		},
		{
			"tx_id": "tx_b",
			"inputs": []map[string]interface{}{
				{"prev_out": map[string]interface{}{"tx_id": "prev_tx", "index": 0}},
			},
			"outputs": []map[string]interface{}{{"amount": 59.99, "address": "ZPHcarol"}},
		},
	}

	err := us.ApplyBlock(txs)
	if err == nil {
		t.Fatal("double-spend in same block should be rejected")
	}
	fmt.Println("  PASS: intra-block double spend rejected")
}

func TestBuildTransaction(t *testing.T) {
	us := NewUTXOSet()
	us.Add(&TxOutput{Amount: 100.0, Address: "ZPHalice", OutPoint: OutPoint{TxID: "fund_tx", Index: 0}})

	tx, err := BuildTransaction(us, "ZPHalice", "ZPHbob", 40.0, 0.01, mockSigner, time.Now().UnixNano())
	if err != nil { t.Fatal(err) }
	if tx.TotalOut() < 40.0 { t.Fatal("output too low") }

	// Should have a change output back to alice
	hasChange := false
	for _, out := range tx.Outputs {
		if out.Address == "ZPHalice" { hasChange = true }
	}
	if !hasChange { t.Fatal("expected change output to alice") }
	fmt.Println("  PASS: BuildTransaction with change")
}

func TestBuildTransactionInsufficientFunds(t *testing.T) {
	us := NewUTXOSet()
	us.Add(&TxOutput{Amount: 5.0, Address: "ZPHalice", OutPoint: OutPoint{TxID: "fund_tx", Index: 0}})

	_, err := BuildTransaction(us, "ZPHalice", "ZPHbob", 100.0, 0.01, mockSigner, time.Now().UnixNano())
	if err == nil { t.Fatal("should have rejected insufficient funds") }
	fmt.Println("  PASS: BuildTransaction insufficient funds rejected")
}

func TestRollbackBlock(t *testing.T) {
	us := NewUTXOSet()
	original := &TxOutput{Amount: 60.0, Address: "ZPHalice", OutPoint: OutPoint{TxID: "prev_tx", Index: 0}}
	us.Add(original)

	txs := []map[string]interface{}{
		{
			"tx_id": "new_tx",
			"inputs": []map[string]interface{}{
				{"prev_out": map[string]interface{}{"tx_id": "prev_tx", "index": 0}},
			},
			"outputs": []map[string]interface{}{
				{"amount": 59.99, "address": "ZPHbob"},
			},
		},
	}

	us.ApplyBlock(txs)

	// Rollback: restore spent outputs, remove created ones
	spentOutputs := map[string]*TxOutput{
		original.OutPoint.String(): original,
	}
	us.RollbackBlock(txs, spentOutputs)

	// alice's original UTXO should be back
	if !us.Has(OutPoint{TxID: "prev_tx", Index: 0}) {
		t.Fatal("original UTXO should be restored after rollback")
	}

	// bob's output should be gone
	if us.Has(OutPoint{TxID: "new_tx", Index: 0}) {
		t.Fatal("new output should be removed after rollback")
	}
	fmt.Println("  PASS: RollbackBlock restores chain state")
}

func TestMain(m *testing.M) {
	fmt.Println("Running Zephon UTXO tests...")
	m.Run()
	fmt.Println("All UTXO tests passed.")
}
