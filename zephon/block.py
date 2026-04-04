import hashlib
import json
import time


class Block:

    def __init__(self, index: int, transactions: list, prev_hash: str, difficulty: int = 4):
        self.index        = index
        self.transactions = transactions
        self.prev_hash    = prev_hash
        self.difficulty   = difficulty
        self.timestamp    = time.time()
        self.nonce        = 0
        self.merkle_root  = self._compute_merkle_root()
        self.block_hash   = self._compute_hash()

    def _compute_hash(self) -> str:
        block_string = json.dumps({
            "index":       self.index,
            "prev_hash":   self.prev_hash,
            "timestamp":   self.timestamp,
            "nonce":       self.nonce,
            "merkle_root": self.merkle_root,
        }, sort_keys=True)
        return hashlib.sha256(block_string.encode()).hexdigest()

    def _compute_merkle_root(self) -> str:
        if not self.transactions:
            return hashlib.sha256(b"empty").hexdigest()
        hashes = [
            hashlib.sha256(json.dumps(tx, sort_keys=True).encode()).hexdigest()
            for tx in self.transactions
        ]
        while len(hashes) > 1:
            if len(hashes) % 2 != 0:
                hashes.append(hashes[-1])
            hashes = [
                hashlib.sha256((hashes[i] + hashes[i+1]).encode()).hexdigest()
                for i in range(0, len(hashes), 2)
            ]
        return hashes[0]

    def mine(self):
        prefix = "0" * self.difficulty
        while not self.block_hash.startswith(prefix):
            self.nonce     += 1
            self.block_hash = self._compute_hash()

    def to_dict(self) -> dict:
        return {
            "index":        self.index,
            "transactions": self.transactions,
            "prev_hash":    self.prev_hash,
            "difficulty":   self.difficulty,
            "timestamp":    self.timestamp,
            "nonce":        self.nonce,
            "merkle_root":  self.merkle_root,
            "block_hash":   self.block_hash,
        }

    @classmethod
    def from_dict(cls, data: dict) -> "Block":
        block             = cls(
            index=data["index"],
            transactions=data["transactions"],
            prev_hash=data["prev_hash"],
            difficulty=data["difficulty"],
        )
        block.timestamp   = data["timestamp"]
        block.nonce       = data["nonce"]
        block.merkle_root = data["merkle_root"]
        block.block_hash  = data["block_hash"]
        return block
