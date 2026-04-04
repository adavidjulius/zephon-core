import time
import hashlib
import json
from zephon.block import Block

MINING_REWARD = 50.0


class Blockchain:

    DIFFICULTY_ADJUSTMENT_INTERVAL = 10
    TARGET_BLOCK_TIME = 60

    def __init__(self, difficulty: int = 4):
        self.difficulty = difficulty
        self.chain = [self._create_genesis_block()]

    def _create_genesis_block(self) -> Block:
        genesis = Block(
            index=0,
            transactions=[],
            prev_hash="0" * 64,
            difficulty=self.difficulty,
        )
        genesis.mine()
        return genesis

    def add_block(self, transactions: list) -> Block:
        prev  = self.chain[-1]
        block = Block(
            index=len(self.chain),
            transactions=transactions,
            prev_hash=prev.block_hash,
            difficulty=self.difficulty,
        )
        block.mine()
        self.chain.append(block)
        self._adjust_difficulty()
        return block

    def is_valid(self) -> bool:
        for i in range(1, len(self.chain)):
            curr = self.chain[i]
            prev = self.chain[i - 1]

            # 1 — block hash must match recomputed hash
            if curr.block_hash != curr._compute_hash():
                return False

            # 2 — chain must link correctly
            if curr.prev_hash != prev.block_hash:
                return False

            # 3 — hash must satisfy PoW difficulty
            if not curr.block_hash.startswith("0" * self.difficulty):
                return False

            # 4 — merkle root must match actual transactions
            if curr.merkle_root != curr._compute_merkle_root():
                return False

        return True

    def get_balance(self, address: str) -> float:
        balance = 0.0
        for block in self.chain:
            for tx in block.transactions:
                if tx.get("receiver") == address:
                    balance += tx.get("amount", 0)
                if tx.get("sender") == address:
                    balance -= tx.get("amount", 0)
                    balance -= tx.get("fee", 0)
        return round(balance, 8)

    def _adjust_difficulty(self):
        if len(self.chain) % self.DIFFICULTY_ADJUSTMENT_INTERVAL == 0:
            recent   = self.chain[-self.DIFFICULTY_ADJUSTMENT_INTERVAL:]
            elapsed  = recent[-1].timestamp - recent[0].timestamp
            expected = self.TARGET_BLOCK_TIME * self.DIFFICULTY_ADJUSTMENT_INTERVAL
            if elapsed < expected / 2:
                self.difficulty += 1
            elif elapsed > expected * 2:
                self.difficulty = max(1, self.difficulty - 1)
