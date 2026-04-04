package core

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/blake2b"
	"golang.org/x/crypto/sha3"
)

// ─────────────────────────────────────────────────────────────────────────────
// Zephon-369 Hash Function
// 369 bits = 46 full bytes + 1 bit (stored in byte 47 as 0x00 or 0x01)
// Output hex: 93 chars (92 hex + "0"/"1" for the 369th bit)
// ─────────────────────────────────────────────────────────────────────────────

func Zephon369(data []byte) []byte {
	// Round 1: SHA3-512 (sponge, quantum-resistant)
	h1 := sha3.New512()
	h1.Write(data)
	r1 := h1.Sum(nil) // 64 bytes

	// Round 2: BLAKE2b-512 keyed with first 32 bytes of Round 1
	h2, err := blake2b.New512(r1[:32])
	if err != nil {
		// fallback: second SHA3 pass with salt
		h2 = sha3.New512()
	}
	h2.Write(data)
	r2 := h2.Sum(nil) // 64 bytes

	// Mix: XOR the two 512-bit outputs
	mixed := make([]byte, 64)
	for i := 0; i < 64; i++ {
		mixed[i] = r1[i] ^ r2[i]
	}

	// Truncate to exactly 369 bits:
	// bytes 0–45  = 368 bits intact
	// byte  46    = MSB only = bit 369 (value: 0x00 or 0x01)
	digest := make([]byte, 47)
	copy(digest[:46], mixed[:46])
	digest[46] = (mixed[46] >> 7) & 0x01

	return digest
}

// Zephon369Hex returns a 93-char hex string representation.
// First 92 chars = 46 bytes = 368 bits
// Last char      = "0" or "1" = bit 369
func Zephon369Hex(data []byte) string {
	digest := Zephon369(data)
	return hex.EncodeToString(digest[:46]) + fmt.Sprintf("%d", digest[46])
}

// MeetsTarget checks if a Zephon-369 hex hash satisfies PoW difficulty.
func MeetsTarget(hash string, difficulty int) bool {
	return strings.HasPrefix(hash, strings.Repeat("0", difficulty))
}

// ─────────────────────────────────────────────────────────────────────────────
// Block — core data structure
// ─────────────────────────────────────────────────────────────────────────────

type Block struct {
	Index        int            `json:"index"`
	Timestamp    int64          `json:"timestamp
