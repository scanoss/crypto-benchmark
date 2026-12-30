This repository has one place that does public-key cryptography a quantum computer breaks. That place is a TLS handshake. I found no other public-key use, so the repository is not ready for post-quantum cryptography, but it has little to migrate.

- **The TLS handshake:** `graphify/security.py`, line 229, calls `self._context.wrap_socket(sock, server_hostname=self.host)`. This is the handshake for outbound HTTPS in an SSRF-guarded connection class.
- **Why it is vulnerable:** TLS key exchange and certificate signatures normally use ECDHE, RSA or ECDSA. The code does not fix the algorithm, because the TLS library negotiates it. I marked it as "unknown" for that reason.
- **Where the algorithm comes from:** The code sets no cipher or key-exchange options, so the algorithm depends on the Python and OpenSSL build. Moving to a hybrid post-quantum key exchange would need an OpenSSL version that supports one. It would not need a code change here.

**What I found that is not affected:**
- **Hashing and HMAC:** The repository uses `hashlib` in many files, and `hmac` in `serve.py`. These are symmetric or hash primitives, so I did not report them. I did not check which hash functions they call.
- **RSA, ECDSA, Ed25519 and similar:** `detect.py` has filename patterns such as `id_rsa`, and `tests/test_security.py` has a fake RSA key header in a test string. Neither calls cryptography.
- **Crypto libraries:** I found no imports of `cryptography`, `Crypto`, `nacl`, `paramiko`, `jwt` or `OpenSSL`.

I searched with pattern matches, so a use under an unusual name could have slipped past them.

```json
{"claims": [{"component": "", "file": "graphify/security.py", "lines": [229, 229], "algorithm": "unknown", "what": "protocol", "verdict": ""}]}
```