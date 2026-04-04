import pytest
import json
from api.app import app, blockchain, mempool, miner, Wallet, Transaction


@pytest.fixture
def client():
    app.config["TESTING"] = True
    with app.test_client() as c:
        yield c


# ══════════════════════════════════════════════════════
# NODE INFO
# ══════════════════════════════════════════════════════

def test_index_returns_coin_name(client):
    r = client.get("/")
    data = r.get_json()
    assert r.status_code == 200
    assert data["data"]["coin"] == "Zephon (ZPH)"
    assert "version"      in data["data"]
    assert "chain_height" in data["data"]
    assert "difficulty"   in data["data"]
    assert "uptime_sec"   in data["data"]

def test_status_endpoint(client):
    r = client.get("/status")
    data = r.get_json()
    assert r.status_code == 200
    assert "chain_height"      in data["data"]
    assert "difficulty"        in data["data"]
    assert "latest_block_hash" in data["data"]
    assert "pending_txns"      in data["data"]
    assert "next_reward_zph"   in data["data"]
    assert data["data"]["chain_valid"] is True


# ══════════════════════════════════════════════════════
# BLOCKS
# ══════════════════════════════════════════════════════

def test_get_blocks_paginated(client):
    r = client.get("/blocks?page=1&per_page=5")
    data = r.get_json()
    assert r.status_code == 200
    assert "items"       in data["data"]
    assert "total"       in data["data"]
    assert "total_pages" in data["data"]
    assert "page"        in data["data"]

def test_get_blocks_default_pagination(client):
    r = client.get("/blocks")
    assert r.status_code == 200
    assert r.get_json()["data"]["per_page"] == 10

def test_get_blocks_invalid_params(client):
    r = client.get("/blocks?page=abc")
    assert r.status_code == 400

def test_get_genesis_block(client):
    r = client.get("/blocks/0")
    assert r.status_code == 200
    data = r.get_json()["data"]
    assert data["index"]     == 0
    assert data["prev_hash"] == "0" * 64

def test_get_block_out_of_range(client):
    r = client.get("/blocks/999999")
    assert r.status_code == 404
    assert r.get_json()["status"] == "error"

def test_get_block_by_valid_hash(client):
    genesis_hash = blockchain.chain[0].block_hash
    r = client.get(f"/blocks/hash/{genesis_hash}")
    assert r.status_code == 200
    assert r.get_json()["data"]["block_hash"] == genesis_hash

def test_get_block_by_invalid_hash(client):
    r = client.get("/blocks/hash/deadbeef000000000000000000000000")
    assert r.status_code == 404

def test_response_has_custom_headers(client):
    r = client.get("/")
    assert "X-Zephon-Node"  in r.headers
    assert "X-Chain-Height" in r.headers


# ══════════════════════════════════════════════════════
# TRANSACTIONS
# ══════════════════════════════════════════════════════

def test_pending_transactions_empty(client):
    mempool._pool.clear()
    r = client.get("/transactions/pending")
    assert r.status_code == 200
    assert r.get_json()["data"]["count"] == 0

def test_submit_valid_transaction(client):
    mempool._pool.clear()
    w1, w2 = Wallet(), Wallet()
    # seed w1 with confirmed balance via genesis block
    coinbase = Transaction("COINBASE", w1.address, 100.0)
    blockchain.chain[0].transactions.append(coinbase.to_dict())

    tx = Transaction(sender=w1.address, receiver=w2.address, amount=5.0, fee=0.01)
    tx.sign(w1)

    r = client.post(
        "/transactions/new",
        data=json.dumps(tx.to_dict()),
        content_type="application/json",
    )
    assert r.status_code == 201
    resp_data = r.get_json()["data"]
    assert "tx_id"   in resp_data
    assert "message" in resp_data

def test_submit_duplicate_transaction_rejected(client):
    mempool._pool.clear()
    w1, w2 = Wallet(), Wallet()
    coinbase = Transaction("COINBASE", w1.address, 100.0)
    blockchain.chain[0].transactions.append(coinbase.to_dict())

    tx = Transaction(sender=w1.address, receiver=w2.address, amount=3.0, fee=0.01)
    tx.sign(w1)

    client.post("/transactions/new",
                data=json.dumps(tx.to_dict()),
                content_type="application/json")

    # submit same tx again
    r = client.post("/transactions/new",
                    data=json.dumps(tx.to_dict()),
                    content_type="application/json")
    assert r.status_code == 422
    assert "duplicate" in r.get_json()["message"]

def test_submit_unsigned_transaction_rejected(client):
    w1, w2 = Wallet(), Wallet()
    tx = Transaction(sender=w1.address, receiver=w2.address, amount=5.0)
    r = client.post("/transactions/new",
                    data=json.dumps(tx.to_dict()),
                    content_type="application/json")
    assert r.status_code == 422

def test_submit_missing_fields_rejected(client):
    r = client.post("/transactions/new",
                    data=json.dumps({"sender": "ZPHabc123"}),
                    content_type="application/json")
    assert r.status_code == 400
    assert "missing fields" in r.get_json()["message"]

def test_submit_non_json_content_type_rejected(client):
    r = client.post("/transactions/new", data="not json at all")
    assert r.status_code == 415

def test_get_transaction_from_mempool(client):
    mempool._pool.clear()
    w1, w2 = Wallet(), Wallet()
    coinbase = Transaction("COINBASE", w1.address, 100.0)
    blockchain.chain[0].transactions.append(coinbase.to_dict())

    tx = Transaction(sender=w1.address, receiver=w2.address, amount=2.0, fee=0.01)
    tx.sign(w1)
    mempool.add_transaction(tx)

    r = client.get(f"/transactions/{tx.tx_id}")
    assert r.status_code == 200
    assert r.get_json()["data"]["location"] == "mempool"

def test_get_transaction_not_found(client):
    r = client.get("/transactions/nonexistent_tx_id_00000000000000")
    assert r.status_code == 404


# ══════════════════════════════════════════════════════
# BALANCE
# ══════════════════════════════════════════════════════

def test_balance_valid_address(client):
    w = Wallet()
    r = client.get(f"/balance/{w.address}")
    assert r.status_code == 200
    data = r.get_json()["data"]
    assert "confirmed_zph" in data
    assert "spendable_zph" in data
    assert "pending_debit" in data

def test_balance_new_wallet_is_zero(client):
    w = Wallet()
    r = client.get(f"/balance/{w.address}")
    assert r.get_json()["data"]["confirmed_zph"] == 0.0

def test_balance_invalid_address_format(client):
    r = client.get("/balance/INVALID_ADDRESS")
    assert r.status_code == 400

def test_balance_short_address_rejected(client):
    r = client.get("/balance/ZPHshort")
    assert r.status_code == 400


# ══════════════════════════════════════════════════════
# WALLET
# ══════════════════════════════════════════════════════

def test_new_wallet_creation(client):
    r = client.post("/wallet/new")
    assert r.status_code == 201
    data = r.get_json()["data"]
    assert data["address"].startswith("ZPH")
    assert len(data["address"]) == 43
    assert "private_key_hex" in data
    assert "public_key_hex"  in data
    assert "warning"         in data

def test_two_wallets_have_different_addresses(client):
    r1 = client.post("/wallet/new").get_json()["data"]
    r2 = client.post("/wallet/new").get_json()["data"]
    assert r1["address"] != r2["address"]


# ══════════════════════════════════════════════════════
# CHAIN VALIDATION
# ══════════════════════════════════════════════════════

def test_chain_validate_passes(client):
    r = client.get("/chain/validate")
    assert r.status_code == 200
    data = r.get_json()["data"]
    assert data["valid"]        is True
    assert data["chain_height"] >= 1
    assert "verified"          in data["message"]


# ══════════════════════════════════════════════════════
# ERROR HANDLERS
# ══════════════════════════════════════════════════════

def test_404_handler(client):
    r = client.get("/this_does_not_exist")
    assert r.status_code == 404
    assert r.get_json()["status"] == "error"

def test_405_handler(client):
    r = client.delete("/blocks")
    assert r.status_code == 405
