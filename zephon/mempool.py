import time
from typing import List, Optional
from zephon.transaction import Transaction


class Mempool:
    MAX_SIZE = 5_000
    MIN_FEE  = 0.0001
    TX_TTL   = 72 * 3600

    def __init__(self):
        self._pool: dict[str, Transaction] = {}

    def add_transaction(self, tx: Transaction) -> tuple[bool, str]:
        if tx.tx_id in self._pool:
            return False, "duplicate: transaction already in mempool"
        if len(self._pool) >= self.MAX_SIZE:
            return False, "mempool full: try again with a higher fee"
        if not tx.is_valid():
            return False, "invalid: signature check failed or bad amounts"
        if tx.sender != "COINBASE" and tx.fee < self.MIN_FEE:
            return False, f"fee too low: minimum is {self.MIN_FEE} ZPH"
        self._pool[tx.tx_id] = tx
        return True, "accepted"

    def get_transactions_for_block(self, max_count: int = 500) -> List[Transaction]:
        self._evict_expired()
        sorted_txs = sorted(self._pool.values(), key=lambda tx: tx.fee, reverse=True)
        return sorted_txs[:max_count]

    def get_pending_count(self) -> int:
        return len(self._pool)

    def get_transaction(self, tx_id: str) -> Optional[Transaction]:
        return self._pool.get(tx_id)

    def contains(self, tx_id: str) -> bool:
        return tx_id in self._pool

    def remove_confirmed(self, tx_ids: List[str]) -> int:
        removed = 0
        for tx_id in tx_ids:
            if tx_id in self._pool:
                del self._pool[tx_id]
                removed += 1
        return removed

    def _evict_expired(self) -> None:
        now   = time.time()
        stale = [tid for tid, tx in self._pool.items() if now - tx.timestamp > self.TX_TTL]
        for tid in stale:
            del self._pool[tid]

    def snapshot(self) -> List[dict]:
        return [tx.to_dict() for tx in self._pool.values()]

    def __len__(self):
        return len(self._pool)

    def __repr__(self):
        return f"Mempool(pending={len(self._pool)}, max={self.MAX_SIZE})"
