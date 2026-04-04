import time
from zephon.block import Block
from zephon.blockchain import Blockchain
from zephon.mempool import Mempool
from zephon.transaction import Transaction


class Miner:
    BLOCK_REWARD     = 50.0
    HALVING_INTERVAL = 210_000
    MAX_TX_PER_BLOCK = 500

    def __init__(self, miner_address: str, blockchain: Blockchain, mempool: Mempool):
        self.miner_address = miner_address
        self.blockchain    = blockchain
        self.mempool       = mempool

    def current_reward(self) -> float:
        halvings = len(self.blockchain.chain) // self.HALVING_INTERVAL
        return round(self.BLOCK_REWARD / (2 ** halvings), 8)

    def _collect_fees(self, transactions: list) -> float:
        return round(sum(tx.fee for tx in transactions if tx.sender != "COINBASE"), 8)

    def mine_block(self) -> dict:
        start_time = time.time()
        pending    = self.mempool.get_transactions_for_block(self.MAX_TX_PER_BLOCK)
        reward     = self.current_reward()
        fees       = self._collect_fees(pending)
        total      = round(reward + fees, 8)

        coinbase = Transaction(sender="COINBASE", receiver=self.miner_address, amount=total)
        all_txns = [coinbase] + pending
        tx_dicts = [tx.to_dict() for tx in all_txns]

        candidate = Block(
            index=len(self.blockchain.chain),
            transactions=tx_dicts,
            prev_hash=self.blockchain.chain[-1].block_hash,
            difficulty=self.blockchain.difficulty,
        )
        candidate.mine()

        self.blockchain.chain.append(candidate)
        self.mempool.remove_confirmed([tx.tx_id for tx in pending])

        return {
            "block_index":  candidate.index,
            "block_hash":   candidate.block_hash,
            "nonce":        candidate.nonce,
            "transactions": len(all_txns),
            "reward_zph":   total,
            "difficulty":   self.blockchain.difficulty,
            "elapsed_sec":  round(time.time() - start_time, 3),
        }

    def get_balance(self) -> float:
        return self.blockchain.get_balance(self.miner_address)
