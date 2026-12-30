The repository has one place that touches quantum-vulnerable public-key cryptography. It is a TLS handshake, and it doesn't fix a key-exchange or signature algorithm.

- **TLS handshake:** `graphify/security.py` line 229 calls `self._context.wrap_socket(sock, server_hostname=self.host)`. This opens a TLS session for HTTPS fetches. The negotiated key exchange and certificate signatures come from the Python `ssl` library and the server. A quantum computer breaks classical ECDHE and RSA/ECDSA certificate signatures. The code doesn't pin or choose any of them. I report it as protocol "TLS" with algorithm "unknown", and I couldn't confirm which algorithms are actually negotiated.

- **No keys, signatures or certificates:** I searched all `.py` files for RSA, ECDSA, Ed25519, DH, key generation, sign/verify, certificate parsing, SSH and the `cryptography`/`Crypto`/`nacl`/`paramiko`/`jwt` libraries. None of it is called. `detect.py` only mentions `id_rsa` and similar names in regexes that flag sensitive files, which is not a cryptographic use.

- **Hashing only:** The rest of the cryptography is `hashlib` (used for IDs and cache keys) and one `hmac` use in `serve.py`. Those are symmetric or hash primitives, which a quantum computer doesn't break outright, so I left them out.

My searches were pattern-based. I didn't open every file, so a use through an unusual import path could have slipped past them.

Nothing needs replacing in the project's own code. The post-quantum exposure is in whatever TLS settings the Python/OpenSSL runtime provides.

```json
{"claims": [{"component": "", "file": "graphify/security.py", "lines": [229, 229], "algorithm": "unknown", "what": "protocol", "verdict": ""}]}
```