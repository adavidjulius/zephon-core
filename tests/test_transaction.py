import pytest
from zephon.transaction import Wallet, Transaction

def test_wallet_address_format():
    w = Wallet()
    assert w.address.startswith("ZPH")
    assert len(w.address) == 43

def test_wallet_two_wallets_differ():
    w1, w2 = Wallet(), Wallet()
    assert w1.address != w2.address

def test_wallet_sign_and_verify():
    w = Wallet()
    sig = w.sign("hello zephon")
    assert Wallet.verify(w.public_key_hex, "hello zephon", sig)

def test_wallet_wrong_data_fails_verify():
    w = Wallet()
    sig = w.sign("original")
    assert not Wallet.verify(w.public_key_hex, "tampered", sig)

def test_coinbase_tx_is_valid():
    w = Wallet()
    tx = Transaction(sender="COINBASE", receiver=w.address, amount=50.0)
    assert tx.is_valid()

def test_normal_tx_unsigned_is_invalid():
    w1, w2 = Wallet(), Wallet()
    tx = Transaction(sender=w1.address, receiver=w2.address, amount=10.0)
    assert not tx.is_valid()

def test_normal_tx_signed_is_valid():
    w1, w2 = Wallet(), Wallet()
    tx = Transaction(sender=w1.address, receiver=w2.address, amount=10.0)
    tx.sign(w1)
    assert tx.is_valid()

def test_wrong_wallet_cannot_sign():
    w1, w2 = Wallet(), Wallet()
    tx = Transaction(sender=w1.address, receiver=w2.address, amount=10.0)
    with pytest.raises(ValueError):
        tx.sign(w2)

def test_tampered_amount_fails():
    w1, w2 = Wallet(), Wallet()
    tx = Transaction(sender=w1.address, receiver=w2.address, amount=10.0)
    tx.sign(w1)
    tx.amount = 999.0
    assert not tx.is_valid()

def test_serialisation_roundtrip():
    w1, w2 = Wallet(), Wallet()
    tx = Transaction(sender=w1.address, receiver=w2.address, amount=7.5)
    tx.sign(w1)
    restored = Transaction.from_dict(tx.to_dict())
    assert restored.tx_id == tx.tx_id
    assert restored.is_valid()
