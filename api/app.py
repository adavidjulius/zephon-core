"""
Zephon (ZPH) — Full REST API Node
Flask-based HTTP interface for the Zephon blockchain.

Endpoints:
  GET  /                          — node info & health
  GET  /status                    — chain stats
  GET  /blocks                    — all blocks (paginated)
  GET  /blocks/<index>            — single block by index
  GET  /blocks/hash/<hash>        — single block by hash
  GET  /transactions/pending      — mempool snapshot
  GET  /transactions/<tx_id>      — lookup transaction by ID
  POST /transactions/new          — submit a signed transaction
  GET  /balance/<address>         — ZPH balance for wallet address
  POST /mine                      — mine a new block
  POST /wallet/new                — generate a new ZPH wallet
  GET  /chain/validate            — full chain integrity check
"""

import time
import logging
from functools import wraps
from flask import Flask, jsonify, request

from zephon.blockchain import Blockchain
from zephon.mempool    import Mempool
from zephon.mining     import Miner
from zephon.transaction import Transaction, Wallet

# ── app setup ──────────────────────────────────────────────────────────────────
app = Flask(__name__)
app.config["JSON_SORT_KEYS"] = False

logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s [%(levelname)s] %(message)s",
)
log = logging.getLogger("zephon.api")

# ── global node state ──────────────────────────────────────────────────────────
NODE_VERSION    = "0.1.0"
NODE_ADDRESS    = "ZPH_NODE_GENESIS_ADDRESS"   # replace with your miner wallet
NODE_START_TIME = time.time()

blockchain = Blockchain(difficulty=4)
mempool    = Mempool()
miner      = Miner(NODE_ADDRESS, blockchain, mempool)

# ── helpers ────────────────────────────────────────────────────────────────────
def success(data: dict, status: int = 200):
    return jsonify({"status": "ok", "data": data}), status


def error(message: str, status: int = 400):
    return jsonify({"status": "error", "message": message}), status


def require_json(f):
    """Decorator — reject non-JSON POST bodies early."""
    @wraps(f)
    def decorated(*args, **kwargs):
        if request.method in ("POST", "PUT") and not request.is_json:
            return error("Content-Type must be application/json", 415)
        return f(*args, **kwargs)
    return decorated


def paginate(items: list, page: int, per_page: int) -> dict:
    total = len(items)
    start = (page - 1) * per_page
    end   = start + per_page
    return {
        "page":        page,
        "per_page":    per_page,
        "total":       total,
        "total_pages": max(1, -(-total // per_page)),
        "items":       items[start:end],
    }


# ── middleware ─────────────────────────────────────────────────────────────────
@app.before_request
def log_request():
    log.info(f"{request.method} {request.path} — from {request.remote_addr}")


@app.after_request
def add_headers(response):
    response.headers["X-Zephon-Node"]  = NODE_VERSION
    response.headers["X-Chain-Height"] = len(blockchain.chain)
    response.headers["Access-Control-Allow-Origin"] = "*"
    return response


# ── error handlers ─────────────────────────────────────────────────────────────
@app.errorhandler(404)
def not_found(e):
    return error("endpoint not found", 404)

@app.errorhandler(405)
def method_not_allowed(e):
    return error("method not allowed", 405)

@app.errorhandler(500)
def server_error(e):
    log.exception("Internal error")
    return error("internal server error", 500)


# ══════════════════════════════════════════════════════════════════════════════
# ROUTES
# ══════════════════════════════════════════════════════════════════════════════

@app.route("/", methods=["GET"])
def index():
    uptime = round(time.time() - NODE_START_TIME, 1)
    return success({
        "coin":         "Zephon (ZPH)",
        "version":      NODE_VERSION,
        "uptime_sec":   uptime,
        "chain_height": len(blockchain.chain),
        "difficulty":   blockchain.difficulty,
        "pending_txns": mempool.get_pending_count(),
        "miner":        NODE_ADDRESS,
    })


@app.route("/status", methods=["GET"])
def status():
    chain  = blockchain.chain
    latest = chain[-1]
    return success({
        "chain_height":      len(chain),
        "difficulty":        blockchain.difficulty,
        "latest_block_hash": latest.block_hash,
        "latest_block_time": latest.timestamp,
        "pending_txns":      mempool.get_pending_count(),
        "next_reward_zph":   miner.current_reward(),
        "chain_valid":       blockchain.is_valid(),
    })


@app.route("/blocks", methods=["GET"])
def get_blocks():
    try:
        page     = max(1, int(request.args.get("page", 1)))
        per_page = min(50, max(1, int(request.args.get("per_page", 10))))
    except ValueError:
        return error("page and per_page must be integers")
    all_blocks = [b.to_dict() for b in reversed(blockchain.chain)]
    return success(paginate(all_blocks, page, per_page))


@app.route("/blocks/<int:index>", methods=["GET"])
def get_block_by_index(index):
    if index < 0 or index >= len(blockchain.chain):
        return error(f"block {index} not found", 404)
    return success(blockchain.chain[index].to_dict())


@app.route("/blocks/hash/<string:block_hash>", methods=["GET"])
def get_block_by_hash(block_hash):
    for block in blockchain.chain:
        if block.block_hash == block_hash:
            return success(block.to_dict())
    return error(f"block with hash {block_hash[:12]}... not found", 404)


@app.route("/transactions/pending", methods=["GET"])
def get_pending_transactions():
    snapshot = mempool.snapshot()
    return success({"count": len(snapshot), "transactions": snapshot})


@app.route("/transactions/<string:tx_id>", methods=["GET"])
def get_transaction(tx_id):
    pending_tx = mempool.get_transaction(tx_id)
    if pending_tx:
        return success({"location": "mempool", "transaction": pending_tx.to_dict()})
    for block in blockchain.chain:
        for tx in block.transactions:
            if tx.get("tx_id") == tx_id:
                return success({
                    "location":    "confirmed",
                    "block_index": block.index,
                    "block_hash":  block.block_hash,
                    "transaction": tx,
                })
    return error(f"transaction {tx_id[:12]}... not found", 404)


@app.route("/transactions/new", methods=["POST"])
@require_json
def submit_transaction():
    body     = request.get_json()
    required = ["sender", "receiver", "amount", "fee",
                "public_key", "signature", "timestamp", "tx_id"]
    missing  = [k for k in required if k not in body]
    if missing:
        return error(f"missing fields: {', '.join(missing)}")
    try:
        tx = Transaction.from_dict(body)
    except (KeyError, ValueError) as e:
        return error(f"malformed transaction: {str(e)}")
    accepted, reason = mempool.add_transaction(tx)
    if not accepted:
        return error(reason, 422)
    log.info(f"New tx: {tx.tx_id[:12]}... | {tx.amount} ZPH | fee {tx.fee}")
    return success({"tx_id": tx.tx_id, "message": "transaction accepted"}, 201)


@app.route("/balance/<string:address>", methods=["GET"])
def get_balance(address):
    if not address.startswith("ZPH") or len(address) != 43:
        return error("invalid ZPH address format")
    balance = blockchain.get_balance(address)
    pending_debit = sum(
        tx.amount + tx.fee
        for tx in mempool._pool.values()
        if tx.sender == address
    )
    return success({
        "address":       address,
        "confirmed_zph": balance,
        "pending_debit": round(pending_debit, 8),
        "spendable_zph": round(balance - pending_debit, 8),
    })


@app.route("/mine", methods=["POST"])
def mine():
    log.info(f"Mining — {mempool.get_pending_count()} pending txns")
    result = miner.mine_block()
    log.info(f"Block #{result['block_index']} mined | "
             f"hash={result['block_hash'][:16]}... | {result['elapsed_sec']}s")
    return success(result, 201)


@app.route("/wallet/new", methods=["POST"])
def new_wallet():
    w = Wallet()
    log.info(f"New wallet: {w.address}")
    return success({
        "address":         w.address,
        "public_key_hex":  w.public_key_hex,
        "private_key_hex": w.private_key_hex,
        "warning":         "Store your private key safely — it cannot be recovered.",
    }, 201)


@app.route("/chain/validate", methods=["GET"])
def validate_chain():
    valid = blockchain.is_valid()
    return success({
        "valid":        valid,
        "chain_height": len(blockchain.chain),
        "message":      "chain integrity verified" if valid
                        else "CHAIN INTEGRITY FAILED — tampering detected",
    }, 200 if valid else 409)


if __name__ == "__main__":
    log.info(f"Starting Zephon Node v{NODE_VERSION}")
    app.run(host="0.0.0.0", port=5000, debug=False)
