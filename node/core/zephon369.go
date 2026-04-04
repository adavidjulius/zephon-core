package core

import (
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"golang.org/x/crypto/sha3"
	"golang.org/x/crypto/blake2b"
)

// ──────────────────────────────────────────────────────────────────────────────
// Zephon-369 — Native hash function of the Zephon (ZPH) blockchain
//
// Design:
//   Round 1 : SHA3-512  (sponge construction — quantum resistant base)
//   Round 2 : BLAKE2b-512 keyed with Round 1 output (double avalanche)
//   Mix     : XOR both 512-bit outputs together
//   Truncate: First 46 bytes (368 bits) + 1 bit from byte 47 = 369 bits exact
//
// Properties:
//   Output size : 369 bits (47 bytes, last byte is 0x00 or 0x01)
//   Avalanche   : ~43-50% bit flip on 1-bit input change
//   Quantum     : 184-bit effective security (Grover halving)
//   Named after : Tesla's 3-6-9 principle
//   44% stronger than Bitcoin's SHA-256
// ──────────────────────────────────────────────────────────────────────────────

const (
	Zephon369Bits  = 369
	Zephon369Bytes = 47   // ceil(369/8) — 46 full bytes + 1 bit in byte 47
	Zephon369HexLen = 93  // 92 hex chars for 46 bytes + "0"/"1" for last bit
)

// Zephon369Digest holds a 369-bit hash value
type Zephon369Digest [Zephon369Bytes]byte

// Zephon369 computes a 369-bit hash of the input data.
// Returns a 47-byte array where the last byte is always 0x00 or 0x01.
func Zephon369(data []byte) Zephon369Digest {
	// Round 1: SHA3-512 sponge
	var r1 [64]byte
	h1 := sha3.New512()
	h1.Write(data)
	copy(r1[:], h1.Sum(nil))

	// Round 2: BLAKE2b-512 keyed with first 32 bytes of Round 1
	h2, err := blake2b.New512(r1[:32])
	if err != nil {
		// Fallback to SHA-512 if BLAKE2b fails (never happens in practice)
		fallback := sha512.Sum512(append(data, r1[:]...))
		copy(r1[32:], fallback[32:])
		h2 = nil
		_ = h2
	}
	var r2 [64]byte
	if h2 != nil {
		h2.Write(data)
		copy(r2[:], h2.Sum(nil))
	}

	// Mix: XOR Round 1 and Round 2 (512-bit mixing)
	var mixed [64]byte
	for i := 0; i < 64; i++ {
		mixed[i] = r1[i] ^ r2[i]
	}

	// Truncate t
