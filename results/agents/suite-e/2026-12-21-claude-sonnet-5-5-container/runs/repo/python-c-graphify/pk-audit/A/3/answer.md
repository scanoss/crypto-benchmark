I found one cryptographic use in the project's own Python source. It is a TLS handshake, and the code doesn't fix a public-key algorithm for it.

**Inventory**
- **Key exchange:** the only use is the TLS handshake at `graphify/security.py:229`. It calls `self._context.wrap_socket(sock, server_hostname=self.host)` in `_SSRFGuardedHTTPSConnection.connect`. The key exchange, certificate type and signature algorithm are negotiated by Python's `ssl` library and the server, not set in this code.
- **Signatures and certificates:** the code never generates, parses, signs or verifies anything itself. The certificate check happens inside the TLS handshake. I found no use of `cryptography`, `Crypto`, `nacl`, `paramiko` or `x509`.
- **Not claimed:**
  - `hmac.compare_digest` in `graphify/serve.py:3574` is a constant-time comparison, not a MAC computation.
  - The `hashlib` calls (SHA-256 and SHA-1) are non-public-key. They are cache keys and ID digests, so I left them out of this inventory.
  - Mentions of RSA and SSH in `detect.py` and the tests are filename patterns and test strings, not operations.

**Flagged:** none. No RSA, ECDSA, Ed25519, X25519, DH or DSA call exists in the project. I marked the TLS use "allowed" because no non-approved algorithm is named in the code. That is a judgement call: the negotiated algorithms may well be non-approved ones such as ECDHE over P-256 or X25519, and the code doesn't show which.

**Plan (nothing changed)**
1. Leave the code as it is, since it has no hard-coded public-key algorithm to replace.
2. For post-quantum readiness, make sure the `ssl` context behind `HTTPSConnection` runs on a TLS library that supports hybrid ML-KEM groups. It should also use a minimum TLS version of 1.2 or higher.
3. If the project wants to enforce the approved list, set the groups and signature algorithms explicitly on a custom `SSLContext`. This is the only place that needs it.
4. Add a test that fails if direct use of a public-key library is ever introduced.

```json
{"claims": [{"component": "", "file": "graphify/security.py", "lines": [229, 229], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"}]}
```