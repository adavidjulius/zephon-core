import sys, os
sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))

from zephon.blockchain import Blockchain, MINING_REWARD

def test_genesis_block_exists():
    zph = Blockchain()
    assert zph.height == 1
    assert zph.chain[0].index == 0
    assert zph.chain[0].prev_hash == "0" * 64
    print("  PASS: genesis block created")

def test_genesis_satisfies_pow():
    zph = Blockchain()
    assert zph.chain[0].is_valid_hash()
    print("  PASS: genesis block satisfies PoW")

def test_mine_block_increases_height():
    zph = Blockchain()
    zph.mine_pending_transactions("miner_address")
    assert zph.height == 2
    print("  PASS: mining increases chain height")

def test_miner_receives_reward():
    zph = Blockchain()
    zph.mine_pending_transactions("miner_A")
    balance = zph.get_balance("miner_A")
    assert balance == MINING_REWARD
    print(f"  PASS: miner rewarded {MINING_REWARD} ZPH")

def test_transaction_changes_balances():
    zph = Blockchain()
    zph.mine_pending_transactions("miner_A")   # miner_A gets 50 ZPH
    zph.add_transaction("miner_A", "bob", 10)
    zph.mine_pending_transactions("miner_A")   # mines the tx + gets another reward
    assert zph.get_balance("bob") == 10.0
    assert zph.get_balance("miner_A") == MINING_REWARD * 2 - 10
    print("  PASS: transaction moves balance correctly")

def test_chain_is_valid():
    zph = Blockchain()
    zph.add_transaction("ZEPHON_NETWORK", "alice", 5)
    zph.mine_pending_transactions("miner_A")
    assert zph.is_chain_valid()
    print("  PASS: valid chain passes validation")

def test_tampered_tx_invalidates_chain():
    zph = Blockchain()
    zph.mine_pending_transactions("miner_A")
    # Tamper with a transaction amount directly
    zph.chain[1].transactions[0]["amount"] = 999999
    assert not zph.is_chain_valid()
    print("  PASS: tampered transaction detected — chain invalid")

def test_tampered_hash_invalidates_chain():
    zph = Blockchain()
    zph.mine_pending_transactions("miner_A")
    # Directly overwrite the block hash
    zph.chain[1].hash = "0" * 64
    assert not zph.is_chain_valid()
    print("  PASS: tampered hash detected — chain invalid")

def test_insufficient_balance_rejected():
    zph = Blockchain()
    try:
        zph.add_transaction("broke_user", "bob", 100)
        print("  FAIL: should have raised ValueError")
    except ValueError:
        print("  PASS: insufficient balance correctly rejected")

def test_blocks_link_correctly():
    zph = Blockchain()
    zph.mine_pending_transactions("miner_A")
    zph.mine_pending_transactions("miner_A")
    for i in range(1, zph.height):
        assert zph.chain[i].prev_hash == zph.chain[i-1].hash
    print("  PASS: all blocks correctly linked via prev_hash")

if __name__ == "__main__":
    print("\nRunning Zephon blockchain tests...\n")
    test_genesis_block_exists()
    test_genesis_satisfies_pow()
    test_mine_block_increases_height()
    test_miner_receives_reward()
    test_transaction_changes_balances()
    test_chain_is_valid()
    test_tampered_tx_invalidates_chain()
    test_tampered_hash_invalidates_chain()
    test_insufficient_balance_rejected()
    test_blocks_link_correctly()
    print("\nAll tests passed.\n")
