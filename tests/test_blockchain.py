import pytest
from zephon.blockchain import Blockchain, MINING_REWARD
from zephon.mempool import Mempool
from zephon.mining import Miner
from zephon.transaction import Wallet, Transaction


@pytest.fixture
def chain():
    return Blockchain(difficulty=2)

@pytest.fixture
def full_setup():
    bc     = Blockchain(difficulty=2)
    pool   = Mempool()
    wallet = Wallet()
    m      = Miner(wallet.address, bc, pool)
    return bc, pool, m, wallet


def test_genesis_block_exists(chain):
    assert len(chain.chain) == 1

def test_genesis_satisfies_pow(chain):
    genesis = chain.chain[0]
    assert genesis.block_hash.startswith("0" * chain.difficulty)

def test_mine_block_increases_height(full_setup):
    bc, pool, miner, _ = full_setup
    miner.mine_block()
    assert len(bc.chain) == 2

def test_miner_receives_reward(full_setup):
    bc, pool, miner, w = full_setup
    miner.mine_block()
    assert bc.get_balance(w.address) == miner.current_reward()

def test_transaction_changes_balances(full_setup):
    bc, pool, miner, w1 = full_setup
    miner.mine_block()
    w2 = Wallet()
    tx = Transaction(sender=w1.address, receiver=w2.address, amount=10.0, fee=0.001)
    tx.sign(w1)
    pool.add_transaction(tx)
    miner.mine_block()
    assert bc.get_balance(w2.address) == 10.0

def test_chain_is_valid(full_setup):
    bc, pool, miner, _ = full_setup
    miner.mine_block()
    miner.mine_block()
    assert bc.is_valid()

def test_tampered_tx_invalidates_chain(full_setup):
    bc, pool, miner, _ = full_setup
    miner.mine_block()
    bc.chain[1].transactions[0]["amount"] = 999999
    assert not bc.is_valid()

def test_tampered_hash_invalidates_chain(full_setup):
    bc, pool, miner, _ = full_setup
    miner.mine_block()
    bc.chain[1].block_hash = "0" * 64
    assert not bc.is_valid()

def test_insufficient_balance_stays_zero(full_setup):
    bc, pool, miner, _ = full_setup
    w = Wallet()
    assert bc.get_balance(w.address) == 0.0

def test_blocks_link_correctly(full_setup):
    bc, pool, miner, _ = full_setup
    miner.mine_block()
    miner.mine_block()
    for i in range(1, len(bc.chain)):
        assert bc.chain[i].prev_hash == bc.chain[i-1].block_hash
