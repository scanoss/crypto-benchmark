This repository is not post-quantum ready, but the exposure is small. In the project's own Rust code I saw one quantum-vulnerable use: the TLS provider setup at `src-tauri/src/lib.rs:603`.

- **TLS provider:** `rustls::crypto::ring::default_provider().install_default()` sets the TLS crypto backend for the whole process. `src-tauri/Cargo.toml` enables `rustls-tls` for `reqwest`, plus `hyper-rustls` and `tokio-rustls`. The default TLS 1.2 and 1.3 handshakes use ECDHE (X25519 or P-256) key exchange and RSA or ECDSA certificate signatures. A quantum computer breaks both. I can't tell from the code which algorithm gets negotiated, so I recorded the algorithm as "unknown".
- **Not counted:** I saw no direct calls to RSA, ECDSA, Ed25519, X25519, DH or similar libraries in the project's own code.
- **Not counted:** The many `reqwest::Client::builder()` calls, such as in `global_proxy.rs:112` and `hermes.rs:116`, only configure HTTP clients. They inherit the TLS backend above, so I didn't count them as separate uses.
- **Not counted:** The SHA-256 hashing and HMAC-SHA-256 calls (for example `services/s3.rs` and `workbuddy_account/quota.rs`) are symmetric or hash primitives. Quantum computers don't break these in the way they break public-key cryptography, so they are not listed.

My searches for the other algorithm names were broad, but I haven't read every file, so I may have missed a call that doesn't use those names.

```json
{"claims": [{"component": "", "file": "src-tauri/src/lib.rs", "lines": [603, 603], "algorithm": "unknown", "what": "protocol", "verdict": ""}]}
```