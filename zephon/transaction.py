import hashlib
import json
import time

from cryptography.hazmat.primitives.asymmetric import ec
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.backends import default_backend
from cryptography.exceptions import InvalidSignature


class Wallet:
    """
    ECDSA keypair for Zephon (ZPH).
    Uses SECP256K1 — same curve as Bitcoin.
    """
    CURVE = ec.SECP256K1()

    def __init__(self):
        self._private_key = ec.generate_private_key(self.CURVE, default_backend())
        self._public_key  = self._private_key.public_key()

    @property
    def private_key_hex(self) -> str:
        raw = self._private_key.private_bytes(
            encoding=serialization.Encoding.DER,
            format=serialization.PrivateFormat.PKCS8,
            encryption_algorithm=serialization.NoEncryption(),
        )
        return raw.hex()

    @property
    def public_key_hex(self) -> str:
        raw = self._public_key.public_bytes(
            encoding=serialization.Encoding.DER,
            format=serialization.PublicFormat.SubjectPublicKeyInfo,
        )
        return raw.hex()

    @property
    def address(self) -> str:
        pub_bytes = self._public_key.public_bytes(
            encoding=serialization.Encoding.DER,
            format=serialization.PublicFormat.SubjectPublicKeyInfo,
        )
        return "ZPH" + hashlib.sha256(pub_bytes).hexdigest()[:40]

    def sign(self, data: str) -> str:
        sig = self._private_key.sign(data.encode(), ec.ECDSA(hashes.SHA256()))
        return sig.hex()

    @staticmethod
    def verify(public_key_hex: str, data: str, signature_hex: str) -> bool:
        try:
            pub_key = serialization.load_der_public_key(
                bytes.fromhex(public_key_hex), backend=default_backend()
            )
            pub_key.verify(
                bytes.fromhex(signature_hex),
                data.encode(),
                ec.ECDSA(hashes.SHA256()),
            )
            return True
        except (InvalidSignature, Exception):
            return False


class Transaction:
    """
    A Zephon transaction: sender → receiver, amount ZPH.
    """
    def __init__(self, sender, receiver, amount, public_key="", fee=0.001):
        self.sender     = sender
        self.receiver   = receiver
        self.amount     = round(amount, 8)
        self.fee        = round(fee, 8)
        self.public_key = public_key
        self.timestamp  = time.time()
        self.signature  = ""
        self.tx_id      = self._compute_id()

    def _payload(self) -> str:
        return json.dumps({
            "sender":    self.sender,
            "receiver":  self.receiver,
            "amount":    self.amount,
            "fee":       self.fee,
            "timestamp": self.timestamp,
        }, sort_keys=True)

    def _compute_id(self) -> str:
        return hashlib.sha256(self._payload().encode()).hexdigest()

    def sign(self, wallet: Wallet) -> None:
        if self.sender == "COINBASE":
            raise ValueError("Coinbase transactions are not signed.")
        if wallet.address != self.sender:
            raise ValueError("Wallet address does not match transaction sender.")
        self.public_key = wallet.public_key_hex
        self.signature  = wallet.sign(self._payload())
        self.tx_id      = self._compute_id()

    def is_valid(self) -> bool:
        if self.amount <= 0 or self.fee < 0:
            return False
        if self.sender == "COINBASE":
            return True
        if not self.signature or not self.public_key:
            return False
        return Wallet.verify(self.public_key, self._payload(), self.signature)

    def to_dict(self) -> dict:
        return {
            "tx_id":      self.tx_id,
            "sender":     self.sender,
            "receiver":   self.receiver,
            "amount":     self.amount,
            "fee":        self.fee,
            "public_key": self.public_key,
            "timestamp":  self.timestamp,
            "signature":  self.signature,
        }

    @classmethod
    def from_dict(cls, data: dict):
        tx = cls(
            sender=data["sender"],
            receiver=data["receiver"],
            amount=data["amount"],
            public_key=data.get("public_key", ""),
            fee=data.get("fee", 0.001),
        )
        tx.timestamp = data["timestamp"]
        tx.signature = data.get("signature", "")
        tx.tx_id     = data["tx_id"]
        return tx

    def __repr__(self):
        return (f"Transaction(id={self.tx_id[:12]}..., "
                f"{self.sender[:10]}... → {self.receiver[:10]}..., "
                f"{self.amount} ZPH)")
