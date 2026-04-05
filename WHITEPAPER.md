# Zephon: A Peer-to-Peer Digital Currency with a Novel 369-Bit Hash Function

**Version 1.0**  
**David Julius**  
**April 2026**

---

## Abstract

Zephon (ZPH) is a decentralized peer-to-peer digital currency built from first principles. It introduces Zephon-369, a novel 369-bit cryptographic hash function combining SHA3-512 and BLAKE2b-512 through XOR mixing, providing stronger collision resistance than Bitcoin's double-SHA256. Zephon uses secp256k1 ECDSA for transaction signing, a Nakamoto-style Proof-of-Work consensus mechanism with automatic difficulty adjustment, a Merkle tree transaction structure, and a TCP-based peer-to-peer network for decentralized block propagation. The total supply is capped at 36,900,000 ZPH with a halving schedule every 210,000 blocks, targeting one block every 60 seconds.

---

## 1. Introduction

Since Bitcoin's introduction in 2008, blockchain technology has proven that trustless peer-to-peer value transfer is possible without central authorities. However, most cryptocurrencies either clone Bitcoin's SHA-256 hash function directly or rely on existing virtual machines like the EVM. Zephon takes a different approach — it is built from scratch with a custom hash function designed specifically for this chain, offering a unique cryptographic identity while preserving the battle-tested principles of Nakamoto consensus.

The name Zephon comes from "zephyr" (light as wind) and "aeon" (lasting as time) — reflecting the design goal of a lightweight, fast, and enduring currency. The number 369 references Nikola Tesla's principle that 3, 6, and 9 are the key numbers of the universe, and corresponds to the exact bit-length of the Zephon-369 hash output.

The core problems Zephon addresses:

1. **Hash monoculture** — most PoW chains use SHA-256 or Keccak, creating shared attack surfaces. Zephon-369 is unique to this chain.
2. **From-scratch transparency** — every component is purpose-built and auditable, with no inherited technical debt from forked codebases.
3. **Simplicity of design** — the protocol is intentionally minimal, making it easier to audit, understand, and extend.

---

## 2. Zephon-369 Hash Function

### 2.1 Design

Zephon-369 is a 369-bit cryptographic hash function with the following construction:

```
Round 1:  r1 = SHA3-512(data)
Round 2:  r2 = BLAKE2b-512(data, key=r1[0:32])
Mix:      mixed[i] = r1[i] XOR r2[i]  for i in 0..63
Truncate: digest = mixed[0:46] + (mixed[46] >> 7)
Output:   369 bits (46 full bytes + 1 bit)
```

The hex representation is 93 characters: 92 hex chars for 46 bytes plus a single "0" or "1" for the 369th bit.

### 2.2 Properties

| Property | Value |
|---|---|
| Output size | 369 bits |
| Round 1 | SHA3-512 (NIST standard, sponge construction) |
| Round 2 | BLAKE2b-512 keyed with Round 1 output |
| Mixing | XOR of both 512-bit outputs |
| Avalanche effect | ~43–50% bit change per 1-bit input change |
| Quantum security | ~184-bit effective (Grover's algorithm halving) |
| Collision resistance | Stronger than SHA-256's 128-bit effective security |

### 2.3 Why 369 Bits

Standard hash functions output powers of 2: 256, 512 bits. By outputting exactly 369 bits, Zephon-369 is structurally incompatible with SHA-256 mining hardware (ASICs), making it ASIC-resistant by design. Any mining hardware must be purpose-built for this specific construction.

### 2.4 Comparison with Bitcoin's SHA-256d

| | Bitcoin SHA-256d | Zephon-369 |
|---|---|---|
| Construction | SHA-256(SHA-256(x)) | SHA3-512 XOR BLAKE2b-512 |
| Output | 256 bits | 369 bits |
| Quantum resistance | 128-bit effective | 184-bit effective |
| ASIC compatibility | Yes | No (non-standard output) |
| Standardised | NIST | Novel |

---

## 3. Transactions

### 3.1 Structure

Every Zephon transaction contains:

```
TxID      : SHA-256(sender | receiver | amount | fee | timestamp)
Sender    : ZPH address (43 characters, "ZPH" prefix)
Receiver  : ZPH address
Amount    : float64 (8 decimal places)
Fee       : float64 (paid to miner)
Timestamp : Unix nanoseconds
PublicKey : secp256k1 compressed public key (hex)
Signature : ECDSA signature over (sender|receiver|amount|fee)
Coinbase  : bool (true for mining reward transactions)
```

### 3.2 Addresses

A ZPH address is derived from a secp256k1 public key:

```
address = "ZPH" + hex(SHA-256(compressed_pubkey))[0:40]
```

This produces a 43-character address always beginning with "ZPH", making Zephon addresses visually distinct and easy to validate.

### 3.3 Signing

Transactions are signed using secp256k1 ECDSA — the same elliptic curve used by Bitcoin. The signed payload is:

```
sign_data = sender + "|" + receiver + "|" + amount + "|" + fee
hash      = SHA-256(sign_data)
signature = ECDSA_Sign(private_key, hash)
```

Nodes verify the signature before accepting any transaction into the mempool.

### 3.4 Coinbase Transactions

The first transaction in every block is a coinbase — created by the network, not signed by any user. It sends the block reward to the miner's address. Coinbase transactions are exempt from signature verification.

---

## 4. Blocks

### 4.1 Block Structure

```
Index       : uint64  — block height
Timestamp   : int64   — Unix nanoseconds
PrevHash    : string  — Zephon-369 hash of previous block (93 chars)
MerkleRoot  : string  — Zephon-369 Merkle root of all transactions
Difficulty  : int     — number of required leading zero hex chars
Nonce       : uint64  — Proof-of-Work counter
Hash        : string  — Zephon-369 hash of this block's header
HashAlgo    : string  — "Zephon-369"
Transactions: []Tx    — list of transactions in this block
```

### 4.2 Block Hash

The block hash is computed as:

```
record = index | timestamp | prev_hash | merkle_root | difficulty | nonce
hash   = Zephon369Hex(record)
```

A block is valid only if its hash begins with `difficulty` leading zero hex characters.

### 4.3 Merkle Tree

Transactions are organised into a binary Merkle tree using Zephon-369 as the leaf and node hash function:

```
leaves      = [Zephon369(tx) for tx in transactions]
while len(leaves) > 1:
    if odd: duplicate last leaf
    leaves = [Zephon369(leaves[i] + leaves[i+1]) for i in 0,2,4...]
merkle_root = leaves[0]
```

This allows efficient transaction inclusion proofs without downloading the full block.

### 4.4 Genesis Block

The Zephon genesis block has a hardcoded timestamp of `1700000000000000000` nanoseconds (November 14, 2023 UTC) and a previous hash of 93 zero characters. Its hash is:

```
0000d9263c1572687b5e9adff9c58868f0cad4d7ba49881a00addf9703d10622
2ae07b0196dc7234b00206fafac60
```

Mined with nonce 90,542 at difficulty 4.

---

## 5. Proof of Work

### 5.1 Mining

Mining is the process of finding a nonce such that:

```
Zephon369Hex(block_header) starts with "0" × difficulty
```

The miner increments the nonce until a valid hash is found. On modern hardware at difficulty 4, this takes tens of thousands of hash computations and completes in milliseconds.

### 5.2 Difficulty Adjustment

Zephon adjusts difficulty every 10 blocks to target a 60-second block time:

```
elapsed  = timestamp(block[n]) - timestamp(block[n-10])
expected = 60 × 10 = 600 seconds

if elapsed < 300:  difficulty += 1  (too fast)
if elapsed > 1200: difficulty -= 1  (too slow)
```

This keeps block production stable regardless of total network hash rate.

### 5.3 Block Reward and Halving

| Era | Blocks | Reward per block |
|---|---|---|
| 1 | 0 – 209,999 | 50 ZPH |
| 2 | 210,000 – 419,999 | 25 ZPH |
| 3 | 420,000 – 629,999 | 12.5 ZPH |
| 4 | 630,000 – 839,999 | 6.25 ZPH |
| ... | ... | ... |

Maximum supply: **36,900,000 ZPH** (halving continues until reward reaches zero).

Transaction fees paid by senders also go to miners, providing long-term incentive after rewards diminish.

---

## 6. Network

### 6.1 Peer-to-Peer Protocol

Zephon nodes communicate over TCP using a JSON message protocol on port 8333. Message types:

| Message | Direction | Purpose |
|---|---|---|
| VERSION | Both | Announce chain height on connect |
| GETBLOCKS | Requester | Request blocks from a given index |
| BLOCK | Sender | Deliver a block |
| TX | Both | Broadcast a new transaction |
| PING/PONG | Both | Keep-alive |

### 6.2 Node Discovery

New nodes connect to known seed nodes using the `-peer` flag. On connection, both nodes exchange VERSION messages containing their chain height. The node with the lower height requests missing blocks via GETBLOCKS.

### 6.3 Block Propagation

When a miner finds a valid block, it is immediately broadcast to all connected peers via a BLOCK message. Each peer validates the block before appending it to their chain and relaying to their own peers.

### 6.4 Mempool

Each node maintains a mempool of unconfirmed transactions sorted by fee descending. When a miner builds a block, it selects up to 500 transactions with the highest fees, ensuring efficient use of block space and proper miner incentives.

---

## 7. Token Economics

### 7.1 Supply

| Parameter | Value |
|---|---|
| Maximum supply | 36,900,000 ZPH |
| Initial block reward | 50 ZPH |
| Halving interval | 210,000 blocks |
| Target block time | 60 seconds |
| Time to first halving | ~4 years |
| Ticker | ZPH |

### 7.2 Distribution

All ZPH enters circulation exclusively through mining. There is no pre-mine, no founder allocation, no ICO. Every ZPH is earned by miners who contribute computational work to secure the network.

### 7.3 Fees

Transaction fees are set by the sender. The default fee in the Zephon wallet CLI is 0.01 ZPH. Higher fees result in faster confirmation as miners prioritise high-fee transactions.

---

## 8. Security

### 8.1 51% Attack

An attacker controlling more than 50% of the network's total hash rate could theoretically rewrite recent blocks. Zephon's security against this attack increases as more miners join the network. The Zephon-369 hash function's non-standard output length prevents repurposing of Bitcoin or other PoW mining hardware, raising the cost of acquiring majority hash power.

### 8.2 Double Spend

A double spend requires an attacker to mine an alternative chain faster than the honest network. With Zephon-369's unique construction, this requires purpose-built hardware unavailable on the open market during the early network phase, providing a natural bootstrapping advantage for honest miners.

### 8.3 Transaction Replay

Each transaction includes a nanosecond-precision timestamp making identical replay transactions produce different TxIDs. Future versions will add explicit chain ID fields.

### 8.4 Quantum Resistance Roadmap

Zephon-369 provides 184-bit effective security against Grover's algorithm — stronger than Bitcoin's 128-bit effective security. However, secp256k1 ECDSA signatures are vulnerable to Shor's algorithm on sufficiently powerful quantum computers. The planned upgrade path is:

- **Phase 1** (current): secp256k1 ECDSA
- **Phase 2**: Hybrid ECDSA + ML-DSA (CRYSTALS-Dilithium)
- **Phase 3**: Full ML-DSA with secp256k1 deprecated

---

## 9. Implementation

Zephon is implemented in two layers:

**Python reference implementation** (`zephon/`) — A complete, readable implementation used for learning, testing, and protocol specification. Not intended for production use.

**Go production node** (`node/`) — A fully concurrent production implementation using:
- `golang.org/x/crypto` for SHA3 and BLAKE2b
- `github.com/decred/dcrd/dcrec/secp256k1/v4` for ECDSA
- `github.com/syndtr/goleveldb` for persistent chain storage
- Standard library `net` for TCP P2P networking
- Standard library `net/http` for the JSON-RPC API

Source code: [github.com/adavidjulius/zephon-core](https://github.com/adavidjulius/zephon-core)

---

## 10. Conclusion

Zephon demonstrates that a complete, functional cryptocurrency can be built from first principles with a novel cryptographic identity. The Zephon-369 hash function gives the chain a unique fingerprint resistant to existing mining hardware. The combination of secp256k1 ECDSA transaction signing, Nakamoto Proof-of-Work consensus, automatic difficulty adjustment, Merkle tree integrity, and TCP peer-to-peer networking produces a secure, decentralized, and auditable digital currency.

Zephon is not a fork. It is not a clone. Every line of code was written specifically for this chain.

---

## References

1. Nakamoto, S. (2008). *Bitcoin: A Peer-to-Peer Electronic Cash System*
2. Bertoni et al. (2011). *The Keccak reference* (SHA-3)
3. Aumasson et al. (2013). *BLAKE2: simpler, smaller, fast as MD5*
4. Johnson, Menezes, Vanstone (2001). *The Elliptic Curve Digital Signature Algorithm (ECDSA)*
5. NIST (2022). *Post-Quantum Cryptography: CRYSTALS-Dilithium*
6. Tesla, N. *The Significance of 3, 6, 9*

---

*Zephon (ZPH) — Light as wind, lasting as time.*
