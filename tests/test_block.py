import sys
import os
sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))

import json
import hashlib
from zephon.block import Block

SAMPLE_TXS = [
    {"sender": "alice_pubkey", "recipient": "bob_pubkey", "amount": 10.0},
    {"sender": "bob_pubkey",   "recipient": "carol_pubkey", "amount": 5.5},
]

def test_block_creation():
    block = Block(index=0, transactions=[], prev_hash="0" * 64)
    assert block.index == 0
    assert block.prev_hash == "0" * 64
    assert block.nonce == 0
    assert len(block.hash) == 64
    print("  PASS: block creation")

def test_hash_is_deterministic():
    block = Block(index=1, transactions=SAMPLE_TXS, prev_hash="abc123")
    h1 = block._compute_hash()
    h2 = block._compute_hash()
    assert h1 == h2
    print("  PASS: hash is deterministic")

def test_hash_changes_when_nonce_changes():
    block = Block(index=1, transactions=[], prev_hash="abc")
    h1 = block.hash
    block.nonce += 1
    block.hash = block._compute_hash()
    assert block.hash != h1
    print("  PASS: nonce changes hash")

def test_merkle_root_empty_block():
    block = Block(index=0, transactions=[], prev_hash="0" * 64)
    assert block.merkle_root == "0" * 64
    print("  PASS: empty block merkle root is all zeroes")

def test_merkle_root_single_tx():
    txs = [{"sender": "a", "recipient": "b", "amount": 1}]
    block = Block(index=0, transactions=txs, prev_hash="0" * 64)
    expected = hashlib.sha256(json.dumps(txs[0], sort_keys=True).encode()).hexdigest()
    assert block.merkle_root == expected
    print("  PASS: single-tx merkle root equals leaf hash")

def test_merkle_root_changes_with_tx_change():
    txs = [{"sender": "a", "recipient": "b", "amount": 1}]
    block = Block(index=0, transactions=txs, prev_hash="0" * 64)
    root1 = block.merkle_root
    block.transactions[0]["amount"] = 999
    block.merkle_root = block._compute_merkle_root()
    assert block.merkle_root != root1
    print("  PASS: merkle root changes when tx is tampered")

def test_serialization_roundtrip():
    block = Block(index=2, transactions=SAMPLE_TXS, prev_hash="deadbeef")
    d = block.to_dict()
    restored = Block.from_dict(d)
    assert restored.index == block.index
    assert restored.hash == block.hash
    assert restored.merkle_root == block.merkle_root
    assert restored.transactions == block.transactions
    print("  PASS: to_dict / from_dict roundtrip")

def test_is_valid_hash_false_by_default():
    block = Block(index=0, transactions=[], prev_hash="0" * 64, difficulty=4)
    result = block.is_valid_hash()
    print(f"  INFO: nonce=0 valid PoW hash = {result} (almost always False)")

if __name__ == "__main__":
    print("\nRunning Zephon block tests...\n")
    test_block_creation()
    test_hash_is_deterministic()
    test_hash_changes_when_nonce_changes()
    test_merkle_root_empty_block()
    test_merkle_root_single_tx()
    test_merkle_root_changes_with_tx_change()
    test_serialization_roundtrip()
    test_is_valid_hash_false_by_default()
    print("\nAll tests passed.\n")
