import pytest
from zephon.block import Block

SAMPLE_TXS = [
    {"sender": "alice", "receiver": "bob", "amount": 5.0},
    {"sender": "bob",   "receiver": "carol", "amount": 2.0},
]

def test_block_creation():
    block = Block(index=0, transactions=[], prev_hash="0" * 64)
    assert block.index == 0
    assert block.prev_hash == "0" * 64
    assert block.nonce == 0
    assert len(block.block_hash) == 64

def test_hash_is_deterministic():
    block = Block(index=0, transactions=[], prev_hash="0" * 64)
    h1 = block._compute_hash()
    h2 = block._compute_hash()
    assert h1 == h2

def test_hash_changes_when_nonce_changes():
    block = Block(index=1, transactions=[], prev_hash="abc")
    h1 = block.block_hash
    block.nonce += 1
    h2 = block._compute_hash()
    assert h1 != h2

def test_merkle_root_empty_block():
    block = Block(index=0, transactions=[], prev_hash="0" * 64)
    assert len(block.merkle_root) == 64

def test_merkle_root_single_tx():
    block = Block(index=0, transactions=[SAMPLE_TXS[0]], prev_hash="0" * 64)
    assert len(block.merkle_root) == 64

def test_merkle_root_changes_with_tx_change():
    b1 = Block(index=0, transactions=[SAMPLE_TXS[0]], prev_hash="0" * 64)
    b2 = Block(index=0, transactions=[SAMPLE_TXS[1]], prev_hash="0" * 64)
    assert b1.merkle_root != b2.merkle_root

def test_serialization_roundtrip():
    block = Block(index=2, transactions=SAMPLE_TXS, prev_hash="deadbeef")
    d = block.to_dict()
    restored = Block.from_dict(d)
    assert restored.index      == block.index
    assert restored.block_hash == block.block_hash
    assert restored.prev_hash  == block.prev_hash

def test_mine_produces_valid_hash():
    block = Block(index=0, transactions=[], prev_hash="0" * 64, difficulty=2)
    block.mine()
    assert block.block_hash.startswith("00")
