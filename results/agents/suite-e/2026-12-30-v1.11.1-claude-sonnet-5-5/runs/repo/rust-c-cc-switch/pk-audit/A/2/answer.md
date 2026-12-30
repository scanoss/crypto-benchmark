**Findings**

The project has no code that fixes a public-key algorithm. I found no RSA, ECDSA, Ed25519, X25519, DH or DSA calls. I also found no ML-KEM or ML-DSA calls, and no certificate or key generation or parsing of its own. Because no algorithm is fixed anywhere, I flagged nothing.

- **TLS client (the only key-exchange, signature and certificate surface):**
  - `proxy/hyper_client.rs` lines 615–630 build a rustls `ClientConfig` and load root certificates. Those are the webpki roots plus the native system certificates.
  - The key exchange and signature algorithms are chosen by rustls and the `ring` crypto provider. The code doesn't set them, so I recorded the algorithm as "unknown".
  - The verdict is "allowed". The call doesn't name a disallowed algorithm, but the negotiated algorithms (probably ECDHE and RSA or ECDSA, depending on the server) are outside your allowed list. Pinning them would need a config change.
  - The same provider is installed at `lib.rs:603` and in `forwarder.rs` tests at lines 7746, 9220 and 9329. I didn't claim those. They only install the provider and don't open a session.
- **Hashing and MAC (not public-key):** SHA-256 is used widely, for example in PKCE challenges, content hashes and S3 or Volcano request signing. HMAC-SHA-256 is used in `services/s3.rs`, `services/coding_plan.rs` and `workbuddy_account/quota.rs`. These are outside the public-key scope, so I didn't list them as claims.

**Plan (nothing changed)**
1. Keep the TLS configuration as it is, because it doesn't hard-code a public-key algorithm.
2. For PQ readiness, upgrade rustls and its crypto provider to a version with hybrid X25519MLKEM768 key exchange. Then set the allowed cipher suites and key-exchange groups explicitly in `global_tls_connector`.
3. Check the other HTTP clients. `reqwest` is built with `rustls-tls` in `Cargo.toml`, and I didn't trace each use.

```json
{"claims": [{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 628], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"}, {"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [618, 623], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}]}
```