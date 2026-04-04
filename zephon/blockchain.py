import time
from zephon.block import Block


# ------------------------------------------------------------------ #
#  Zephon chain constants                                              #
# ------------------------------------------------------------------ #

MINING_REWARD = 50.0        # ZPH rewarded to miner per block
INITIAL_DIFFICULTY = 4      # Hash must start with 4 zeroes
BLOCK_TARGET_SECONDS = 60   # We want one block every ~60 seconds
DIFFICULTY_ADJUST_EVERY = 10  # Recalculate difficulty every 10 blocks


class Blockchain:
    """
    The Zephon (ZPH) blockchain.

    Holds the full chain of blocks and enforces all chain rules:
      - Genesis block creation
      - Linking blocks via prev_hash
      - Proof-of-Work mining
      - Chain validation
      - Difficulty adjustment
    """

    def __init__(self):
        self.chain = []
        self.pending_transactions = []   # mempool — txs waiting to be mined
        self.difficulty = INITIAL_DIFFICULTY
        self.chain.append(self._create_genesis_block())

    # ------------------------------------------------------------------ #
    #  Genesis                                                             #
    # ------------------------------------------------------------------ #

    def _create_genesis_block(self):
        """
        The very first ZPH block.
        prev_hash is all zeroes — there is no block before this one.
        """
        genesis = Block(
            index=0,
            transactions=[],
            prev_hash="0" * 64,
            difficulty=self.difficulty,
        )
        # Mine the genesis block so it satisfies PoW from the start
        genesis = self._mine_block(genesis)
        print(f"[Zephon] Genesis block mined. Hash: {genesis.hash[:20]}...")
        return genesis

    # ------------------------------------------------------------------ #
    #  Mining                                                              #
    # ------------------------------------------------------------------ #

    def _mine_block(self, block):
        """
        Proof of Work: keep incrementing nonce until the hash
        starts with `difficulty` leading zeroes.

        e.g. difficulty=4 → hash must start with '0000'
        """
        block.nonce = 0
        block.hash = block._compute_hash()

        while not block.is_valid_hash():
            block.nonce += 1
            block.hash = block._compute_hash()

        return block

    def mine_pending_transactions(self, miner_address):
        """
        Take all pending transactions, bundle them into a new block,
        mine it (PoW), and add it to the chain.

        The miner gets MINING_REWARD ZPH as payment for doing the work.
        """
        # Reward transaction — new ZPH created and sent to the miner
        reward_tx = {
            "sender": "ZEPHON_NETWORK",
            "recipient": miner_address,
            "amount": MINING_REWARD,
        }
        transactions = self.pending_transactions + [reward_tx]

        new_block = Block(
            index=len(self.chain),
            transactions=transactions,
            prev_hash=self.last_block.hash,
            difficulty=self.difficulty,
        )

        new_block = self._mine_block(new_block)
        self.chain.append(new_block)
        self.pending_transactions = []   # clear mempool

        # Adjust difficulty every N blocks
        if len(self.chain) % DIFFICULTY_ADJUST_EVERY == 0:
            self._adjust_difficulty()

        print(f"[Zephon] Block #{new_block.index} mined. "
              f"Nonce: {new_block.nonce}  Hash: {new_block.hash[:20]}...")
        return new_block

    # ------------------------------------------------------------------ #
    #  Transactions                                                        #
    # ------------------------------------------------------------------ #

    def add_transaction(self, sender, recipient, amount):
        """
        Add a transaction to the mempool.
        It will be included in the next mined block.
        """
        if amount <= 0:
            raise ValueError("Transaction amount must be positive.")
        if self.get_balance(sender) < amount and sender != "ZEPHON_NETWORK":
            raise ValueError(f"Insufficient balance. {sender} has {self.get_balance(sender)} ZPH.")

        tx = {"sender": sender, "recipient": recipient, "amount": amount}
        self.pending_transactions.append(tx)
        return tx

    # ------------------------------------------------------------------ #
    #  Balances                                                            #
    # ------------------------------------------------------------------ #

    def get_balance(self, address):
        """
        Walk the entire chain and sum up all incoming and outgoing
        transactions for this address.

        This is the simple balance model — Phase 3 will replace this
        with a proper UTXO set for performance.
        """
        balance = 0.0
        for block in self.chain:
            for tx in block.transactions:
                if tx["recipient"] == address:
                    balance += tx["amount"]
                if tx["sender"] == address:
                    balance -= tx["amount"]
        return round(balance, 8)

    # ------------------------------------------------------------------ #
    #  Validation                                                          #
    # ------------------------------------------------------------------ #

    def is_chain_valid(self):
        """
        Walk the entire chain and verify every block:
          1. Its hash matches its contents (not tampered)
          2. Its prev_hash matches the actual previous block's hash
          3. Its merkle root matches its transactions (not tampered)
          4. Its hash satisfies Proof of Work
        """
        for i in range(1, len(self.chain)):
            current = self.chain[i]
            previous = self.chain[i - 1]

            # 1. Block's stored hash must match a fresh computation
            if current.hash != current._compute_hash():
                print(f"[INVALID] Block #{i} hash mismatch — data was tampered.")
                return False

            # 2. prev_hash must point to the actual previous block
            if current.prev_hash != previous.hash:
                print(f"[INVALID] Block #{i} prev_hash doesn't match block #{i-1} hash.")
                return False

            # 3. Merkle root must match the transactions inside
            if not current.has_valid_merkle_root():
                print(f"[INVALID] Block #{i} merkle root mismatch — transactions tampered.")
                return False

            # 4. Hash must satisfy PoW
            if not current.is_valid_hash():
                print(f"[INVALID] Block #{i} hash doesn't satisfy PoW difficulty.")
                return False

        return True

    # ------------------------------------------------------------------ #
    #  Difficulty adjustment                                               #
    # ------------------------------------------------------------------ #

    def _adjust_difficulty(self):
        """
        Compare how long the last N blocks actually took vs the target.
        Speed up = raise difficulty. Slow down = lower difficulty.
        Minimum difficulty is 1.
        """
        if len(self.chain) < DIFFICULTY_ADJUST_EVERY + 1:
            return

        oldest = self.chain[-DIFFICULTY_ADJUST_EVERY]
        newest = self.chain[-1]
        actual_time = newest.timestamp - oldest.timestamp
        expected_time = BLOCK_TARGET_SECONDS * DIFFICULTY_ADJUST_EVERY

        if actual_time < expected_time / 2:
            self.difficulty += 1
            print(f"[Zephon] Difficulty increased to {self.difficulty} (blocks too fast)")
        elif actual_time > expected_time * 2:
            self.difficulty = max(1, self.difficulty - 1)
            print(f"[Zephon] Difficulty decreased to {self.difficulty} (blocks too slow)")
        else:
            print(f"[Zephon] Difficulty unchanged at {self.difficulty}")

    # ------------------------------------------------------------------ #
    #  Helpers                                                             #
    # ------------------------------------------------------------------ #

    @property
    def last_block(self):
        """The most recent block in the chain."""
        return self.chain[-1]

    @property
    def height(self):
        """Current chain height (number of blocks)."""
        return len(self.chain)

    def to_dict(self):
        """Serialize the full chain."""
        return [block.to_dict() for block in self.chain]

    def __repr__(self):
        return (f"Blockchain(height={self.height}, "
                f"difficulty={self.difficulty}, "
                f"pending_txs={len(self.pending_transactions)})")
