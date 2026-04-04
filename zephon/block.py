import hashlib
import json
import time


class Block:
    """
    A single block in the Zephon (ZPH) blockchain.

    Each block contains:
      - A header (index, timestamp, nonce, difficulty, prev_hash, merkle_root)
      - A list of transactions
      - Its own hash, computed from the header fields
    """

    def __init__(self, index, transactions, prev_hash, difficulty=4):
        self.index = index
        self.timestamp = time.time()
        self.transactions = transactions
        self.prev_hash = prev_hash
        self.difficulty = difficulty
        self.nonce = 0
        self.merkle_root = self._compute_merkle_root()
        self.hash = self._compute_hash()

    # ------------------------------------------------------------------ #
    #  Hashing                                                             #
    # ------------------------------------------------------------------ #

    def _compute_hash(self):
        """
        SHA-256 over the block header fields.
        Changing *any* field produces a completely different hash.
        """
        header = {
            "index": self.index,
            "timestamp": self.timestamp,
            "prev_hash": self.prev_hash,
            "merkle_root": self.merkle_root,
            "nonce": self.nonce,
            "difficulty": self.difficulty,
        }
        raw = json.dumps(header, sort_keys=True).encode()
        return hashlib.sha256(raw).hexdigest()

    def _compute_merkle_root(self):
        """
        Build a Merkle tree from transaction IDs and return the root hash.

        Each transaction is hashed → leaf nodes.
        Pairs of leaves are hashed together until one root remains.
        An empty block uses a zero hash.
        """
        if not self.transactions:
            return "0" * 64

        # Leaf nodes: hash each transaction's JSON representation
        leaves = [
            hashlib.sha256(json.dumps(tx, sort_keys=True).encode()).hexdigest()
            for tx in self.transactions
        ]

        # Walk up the tree — pad with last element if odd count
        while len(leaves) > 1:
            if len(leaves) % 2 != 0:
                leaves.append(leaves[-1])
            leaves = [
                hashlib.sha256((leaves[i] + leaves[i + 1]).encode()).hexdigest()
                for i in range(0, len(leaves), 2)
            ]

        return leaves[0]

    # ------------------------------------------------------------------ #
    #  Validation                                                          #
    # ------------------------------------------------------------------ #

    def is_valid_hash(self):
        """
        A valid ZPH block hash must start with `difficulty` leading zeroes.
        This is the Proof-of-Work requirement.

        e.g. difficulty=4 → hash must start with '0000'
        """
        return self.hash.startswith("0" * self.difficulty)

    def has_valid_merkle_root(self):
        """Recompute the merkle root and check it matches the stored value."""
        return self.merkle_root == self._compute_merkle_root()

    # ------------------------------------------------------------------ #
    #  Serialization                                                       #
    # ------------------------------------------------------------------ #

    def to_dict(self):
        """Serialize the block to a plain dict (for JSON, network, storage)."""
        return {
            "index": self.index,
            "timestamp": self.timestamp,
            "transactions": self.transactions,
            "prev_hash": self.prev_hash,
            "merkle_root": self.merkle_root,
            "nonce": self.nonce,
            "difficulty": self.difficulty,
            "hash": self.hash,
        }

    @classmethod
    def from_dict(cls, data):
        """
        Reconstruct a Block from a dict.
        Used when receiving blocks over the network or loading from storage.
        """
        block = cls.__new__(cls)
        block.index = data["index"]
        block.timestamp = data["timestamp"]
        block.transactions = data["transactions"]
        block.prev_hash = data["prev_hash"]
        block.merkle_root = data["merkle_root"]
        block.nonce = data["nonce"]
        block.difficulty = data["difficulty"]
        block.hash = data["hash"]
        return block

    def __repr__(self):
        return (
            f"Block(index={self.index}, "
            f"hash={self.hash[:12]}..., "
            f"txs={len(self.transactions)}, "
            f"nonce={self.nonce})"
        )
