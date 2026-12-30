This repository has one use of quantum-vulnerable public-key cryptography. It is a TLS session opened in `graphify/security.py`, and I'd call the repository not yet ready for post-quantum cryptography.

- **TLS handshake:** `graphify/security.py` line 229 calls `self._context.wrap_socket(sock, server_hostname=self.host)`. That starts a TLS handshake for outbound HTTPS fetches. The code doesn't choose the key exchange or signature algorithms. The Python `ssl` module and the server negotiate them, and today that normally means ECDHE or RSA/ECDSA, which a quantum computer breaks. I recorded the algorithm as "unknown" because the call doesn't fix one.
- **No other public-key use:** My searches found no use of RSA, ECDSA, Ed25519, DH, X.509 or SSH. They also found no use of the `cryptography`, `Crypto`, `OpenSSL` or `paramiko` libraries, and no explicit key generation, signing or key-agreement calls.
- **Symmetric uses:** The code also uses `hashlib` for hashing (cache keys and IDs) and `hmac` at `graphify/serve.py` line 3565. Those aren't public-key operations, so I left them out.

The searches were pattern-based. I read only the code around the TLS call, not the other files.

```json
{"claims": [{"component": "", "file": "graphify/security.py", "lines": [229, 229], "algorithm": "unknown", "what": "protocol", "verdict": ""}]}
```