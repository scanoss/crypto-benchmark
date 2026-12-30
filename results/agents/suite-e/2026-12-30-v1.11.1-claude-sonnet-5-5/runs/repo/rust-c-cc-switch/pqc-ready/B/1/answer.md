**Short answer:** I found no direct use of quantum-vulnerable public-key cryptography in the project's Rust code. I can't call it fully ready for post-quantum cryptography, because TLS is used and its handshake is not post-quantum.

The inventory has 67 findings, all in the project's own code. None is RSA, ECDSA, ECDH, DH, DSA, Ed25519 or X25519. What it does contain:

- **Hashing:** SHA-256 in many places, such as PKCE challenges, fingerprints and S3 signing. A quantum computer doesn't break it in a way that matters for these uses.
- **MACs:** HMAC-SHA-256 in `coding_plan.rs`, `s3.rs` and `workbuddy_account/quota.rs`. These are symmetric and not broken.
- **Random IDs:** `crypto.randomUUID` in TypeScript files. These are out of scope, and they aren't public-key cryptography anyway.

**TLS, which is the quantum-relevant part:** the code opens TLS client sessions through `tokio-rustls` in `src-tauri/src/proxy/hyper_client.rs`. The handshake uses key exchange and certificate signatures that a quantum computer breaks. The source doesn't fix which algorithms are used, so I report them as "unknown". The inventory marks both calls unreachable, so they may not run in the application.

I did not claim these related lines, because they set up TLS but don't perform a handshake:

- `rustls` ring provider install, `lib.rs:603`
- `HttpsConnectorBuilder`, `hyper_client.rs:62`
- `rustls::ClientConfig::builder`, `hyper_client.rs:625`
- Root certificate loading, `hyper_client.rs:62-63` and `617-623`

**Migration action:** check the `rustls` provider and its version for hybrid post-quantum key exchange support, such as X25519MLKEM768. That is the only quantum-relevant item here.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 432], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 538], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```