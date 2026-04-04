package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	"github.com/decred/dcrd/dcrec/secp256k1/v4/ecdsa"
)

const (
	defaultNode    = "http://localhost:8332"
	walletFile     = "wallet.json"
	version        = "0.1.0"
)

// ── Wallet ────────────────────────────────────────────────────────────────────

type WalletData struct {
	Address    string `json:"address"`
	PublicKey  string `json:"public_key"`
	PrivateKey string `json:"private_key"` // hex-encoded — keep this secret
}

func generateWallet() (*WalletData, error) {
	privKey, err := secp256k1.GeneratePrivateKey()
	if err != nil {
		return nil, err
	}
	pubKey     := privKey.PubKey()
	compressed := pubKey.SerializeCompressed()
	h          := sha256.Sum256(compressed)
	address    := "ZPH" + hex.EncodeToString(h[:])[:40]

	return &WalletData{
		Address:    address,
		PublicKey:  hex.EncodeToString(compressed),
		PrivateKey: hex.EncodeToString(privKey.Serialize()),
	}, nil
}

func saveWallet(w *WalletData) error {
	data, err := json.MarshalIndent(w, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(walletFile, data, 0600) // 0600 = owner read/write only
}

func loadWallet() (*WalletData, error) {
	data, err := os.ReadFile(walletFile)
	if err != nil {
		return nil, errors.New("no wallet found — run: zephon-wallet new")
	}
	var w WalletData
	if err := json.Unmarshal(data, &w); err != nil {
		return nil, err
	}
	return &w, nil
}

// ── Signing ───────────────────────────────────────────────────────────────────

func signTransaction(privHex, sender, receiver string, amount, fee float64) (string, error) {
	privBytes, err := hex.DecodeString(privHex)
	if err != nil {
		return "", err
	}
	privKey := secp256k1.PrivKeyFromBytes(privBytes)
	data       := fmt.Sprintf("%s|%s|%.8f|%.8f", sender, receiver, amount, fee)
	hash       := sha256.Sum256([]byte(data))
	sig        := ecdsa.Sign(privKey, hash[:])
	return hex.EncodeToString(sig.Serialize()), nil
}

// ── RPC calls ─────────────────────────────────────────────────────────────────

func getStatus(node string) (map[string]interface{}, error) {
	return httpGet(node + "/status")
}

func getBalance(node, address string) (float64, error) {
	resp, err := httpGet(node + "/balance/" + address)
	if err != nil {
		return 0, err
	}
	bal, ok := resp["balance"].(float64)
	if !ok {
		return 0, nil
	}
	return bal, nil
}

func sendTransaction(node string, w *WalletData, receiver string, amount, fee float64) (map[string]interface{}, error) {
	ts  := time.Now().UnixNano()
	sig, err := signTransaction(w.PrivateKey, w.Address, receiver, amount, fee)
	if err != nil {
		return nil, err
	}

	payload := map[string]interface{}{
		"sender":     w.Address,
		"receiver":   receiver,
		"amount":     amount,
		"fee":        fee,
		"timestamp":  ts,
		"public_key": w.PublicKey,
		"signature":  sig,
		"coinbase":   false,
	}
	return httpPost(node+"/tx/send", payload)
}

func getBlocks(node string, limit int) ([]interface{}, error) {
	resp, err := httpGet(fmt.Sprintf("%s/blocks?limit=%d", node, limit))
	if err != nil {
		return nil, err
	}
	blocks, _ := resp["blocks"].([]interface{})
	return blocks, nil
}

// ── HTTP helpers ──────────────────────────────────────────────────────────────

func httpGet(url string) (map[string]interface{}, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("cannot reach node at %s\nIs it running? Try: go run main.go", url)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(body, &result)
	if errMsg, ok := result["error"].(string); ok {
		return nil, errors.New(errMsg)
	}
	return result, nil
}

func httpPost(url string, payload interface{}) (map[string]interface{}, error) {
	data, _ := json.Marshal(payload)
	resp, err := http.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("cannot reach node: %s", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(body, &result)
	if errMsg, ok := result["error"].(string); ok {
		return nil, errors.New(errMsg)
	}
	return result, nil
}

// ── CLI commands ──────────────────────────────────────────────────────────────

func cmdNew() {
	if _, err := os.Stat(walletFile); err == nil {
		fmt.Println("Wallet already exists. Delete wallet.json first to create a new one.")
		return
	}
	w, err := generateWallet()
	if err != nil {
		fmt.Println("Error generating wallet:", err)
		return
	}
	if err := saveWallet(w); err != nil {
		fmt.Println("Error saving wallet:", err)
		return
	}
	fmt.Println()
	fmt.Println("  New Zephon wallet created")
	fmt.Println()
	fmt.Println("  Address   :", w.Address)
	fmt.Println("  Public key:", w.PublicKey[:20]+"...")
	fmt.Println()
	fmt.Println("  Wallet saved to wallet.json")
	fmt.Println("  KEEP wallet.json SAFE — it contains your private key.")
	fmt.Println()
}

func cmdAddress() {
	w, err := loadWallet()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println()
	fmt.Println("  Address   :", w.Address)
	fmt.Println("  Public key:", w.PublicKey[:20]+"...")
	fmt.Println()
}

func cmdBalance(node string) {
	w, err := loadWallet()
	if err != nil {
		fmt.Println(err)
		return
	}
	balance, err := getBalance(node, w.Address)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println()
	fmt.Printf("  %s\n", w.Address)
	fmt.Printf("  Balance: %.8f ZPH\n", balance)
	fmt.Println()
}

func cmdSend(node string, args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: zephon-wallet send <receiver> <amount> [fee]")
		return
	}
	receiver := args[0]
	amount, err := strconv.ParseFloat(args[1], 64)
	if err != nil || amount <= 0 {
		fmt.Println("Invalid amount.")
		return
	}
	fee := 0.01 // default fee
	if len(args) >= 3 {
		fee, _ = strconv.ParseFloat(args[2], 64)
	}

	if !strings.HasPrefix(receiver, "ZPH") || len(receiver) != 43 {
		fmt.Println("Invalid ZPH address. Must start with ZPH and be 43 characters.")
		return
	}

	w, err := loadWallet()
	if err != nil {
		fmt.Println(err)
		return
	}

	// Check balance before sending
	balance, err := getBalance(node, w.Address)
	if err != nil {
		fmt.Println("Error checking balance:", err)
		return
	}
	if balance < amount+fee {
		fmt.Printf("Insufficient balance. Have %.8f ZPH, need %.8f ZPH\n", balance, amount+fee)
		return
	}

	fmt.Println()
	fmt.Printf("  Sending %.8f ZPH to %s\n", amount, receiver)
	fmt.Printf("  Fee: %.8f ZPH\n", fee)
	fmt.Println("  Signing transaction...")

	result, err := sendTransaction(node, w, receiver, amount, fee)
	if err != nil {
		fmt.Println("  Error:", err)
		return
	}

	fmt.Println("  Status :", result["status"])
	fmt.Println("  TX ID  :", result["tx_id"])
	fmt.Println()
	fmt.Println("  Transaction submitted to mempool.")
	fmt.Println("  It will be confirmed in the next mined block.")
	fmt.Println()
}

func cmdStatus(node string) {
	status, err := getStatus(node)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println()
	fmt.Println("  Zephon Node Status")
	fmt.Println("  ──────────────────")
	fmt.Printf("  Chain      : %v (%v)\n", status["chain"], status["ticker"])
	fmt.Printf("  Height     : %.0f blocks\n", status["height"])
	fmt.Printf("  Difficulty : %.0f\n", status["difficulty"])
	fmt.Printf("  Latest hash: %v\n", status["latest_hash"])
	fmt.Printf("  Mempool    : %.0f pending txs\n", status["mempool_txs"])
	fmt.Println()
}

func cmdBlocks(node string, args []string) {
	limit := 5
	if len(args) > 0 {
		limit, _ = strconv.Atoi(args[0])
	}
	blocks, err := getBlocks(node, limit)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println()
	fmt.Printf("  Last %d blocks\n", limit)
	fmt.Println("  ──────────────────────────────────────────")
	for _, b := range blocks {
		block := b.(map[string]interface{})
		hash  := fmt.Sprintf("%v", block["hash"])
		short := hash[:12] + "..." + hash[len(hash)-6:]
		fmt.Printf("  #%.0f  %s  nonce=%.0f  txs=%.0f\n",
			block["index"],
			short,
			block["nonce"],
			float64(len(block["transactions"].([]interface{}))),
		)
	}
	fmt.Println()
}

func cmdHelp() {
	fmt.Println()
	fmt.Println("  Zephon Wallet v" + version)
	fmt.Println()
	fmt.Println("  Commands:")
	fmt.Println("    new                   Create a new wallet")
	fmt.Println("    address               Show your ZPH address")
	fmt.Println("    balance               Check your ZPH balance")
	fmt.Println("    send <to> <amt> [fee] Send ZPH to an address")
	fmt.Println("    status                Show node status")
	fmt.Println("    blocks [n]            Show last N blocks (default 5)")
	fmt.Println("    help                  Show this help")
	fmt.Println()
	fmt.Println("  Node: " + defaultNode)
	fmt.Println()
}

// ── Entry point ───────────────────────────────────────────────────────────────

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		cmdHelp()
		return
	}

	node := defaultNode
	cmd  := args[0]
	rest := args[1:]

	switch cmd {
	case "new":
		cmdNew()
	case "address":
		cmdAddress()
	case "balance":
		cmdBalance(node)
	case "send":
		cmdSend(node, rest)
	case "status":
		cmdStatus(node)
	case "blocks":
		cmdBlocks(node, rest)
	case "help", "--help", "-h":
		cmdHelp()
	default:
		fmt.Printf("Unknown command: %s\n", cmd)
		cmdHelp()
	}
}
