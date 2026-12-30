The repository has one use of quantum-vulnerable public-key cryptography that I could see. It is not ready for post-quantum cryptography, because that use depends on whatever key exchange and certificates the TLS stack negotiates.

- **TLS client connection:** `graphify/security.py`, lines 229–229. `_SSRFGuardedHTTPSConnection.connect` calls `self._context.wrap_socket(sock, server_hostname=self.host)`, which starts a TLS handshake. The handshake uses key exchange (ECDHE or DH) and certificate signatures (RSA or ECDSA). A quantum computer breaks both. The code doesn't fix the algorithms. The default `ssl` context and the server's certificate choose them, so I report the algorithm as "unknown".

I found no direct use of RSA, ECDSA, Ed25519, ECDH, DH or DSA. No crypto libraries such as `cryptography`, `Crypto`, `nacl`, `paramiko` or `jwt` are imported. The other crypto I found is hashing (SHA-1, SHA-256, MD5, BLAKE2b) and `hmac.compare_digest` in `graphify/serve.py`. Quantum computers don't break these in the same way, so I left them out. My searches were pattern-based, so a use written in an unusual way could have slipped past them.

```json
{"claims": [{"component": "", "file": "graphify/security.py", "lines": [229, 229], "algorithm": "unknown", "what": "protocol", "verdict": ""}]}
```