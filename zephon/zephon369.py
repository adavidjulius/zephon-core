#!/usr/bin/env python3
"""
zephon369.py — Zephon-369 hash function reference implementation
Used in the Python test layer (zephon/ package)
"""
import hashlib

def zephon369(data: bytes) -> bytes:
    """
    Zephon-369: 369-bit hash function
    Round 1 : SHA3-512
    Round 2 : BLAKE2b-512 keyed with Round 1 output
    Mix     : XOR both outputs
    Truncate: 46 bytes + 1 bit = 369 bits
    """
    if isinstance(data, str):
        data = data.encode('utf-8')
    r1 = hashlib.sha3_512(data).digest()
    r2 = hashlib.blake2b(data, key=r1[:32], digest_size=64).digest()
    mixed = bytes(a ^ b for a, b in zip(r1, r2))
    return mixed[:46] + bytes([(mixed[46] >> 7) & 1])

def zephon369_hex(data) -> str:
    """Returns 93-char hex string (92 hex + 1 bit char)"""
    if isinstance(data, str):
        data = data.encode('utf-8')
    h = zephon369(data)
    return h[:46].hex() + str(h[46])

def meets_pow_target(hex_hash: str, difficulty: int) -> bool:
    return hex_hash[:difficulty] == '0' * difficulty
