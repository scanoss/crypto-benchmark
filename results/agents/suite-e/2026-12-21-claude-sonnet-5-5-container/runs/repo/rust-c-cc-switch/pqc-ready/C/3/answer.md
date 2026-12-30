**Short answer:** The code has no direct use of quantum-vulnerable public-key primitives. It is not PQC-ready, though, because its TLS connections use classical key exchange and certificates, and these come from dependencies.

**What the scan and my search found**
- The inventory has 56 findings, all in project code. None is RSA, ECDSA, Ed25519, ECDH, X25519, DH or DSA. I also searched the Rust source for those names and for common key and signature types. I found no direct use.
- Most findings are SHA-256 hashes, HMAC-SHA256 and random UUIDs. A quantum computer does not break these in the way it breaks public-key schemes, so I left them out. SHA-256 is used for OAuth PKCE challenges, fingerprints and the S3 and Volcengine request signing.
- The only public-key exposure is TLS through `rustls` and `hyper-rustls`. A TLS handshake uses classical key exchange (ECDHE) and certificate signatures (RSA or ECDSA), and a quantum computer breaks both. The choice of algorithms is made inside the library. The code only opens the TLS context.

**TLS contexts that the code opens**
- `src-tauri/src/proxy/hyper_client.rs`, lines 62–63: `HttpsConnectorBuilder::new().with_webpki_roots()`. This builds an HTTPS connector that validates server certificates against the webpki roots.
- `src-tauri/src/proxy/hyper_client.rs`, line 625: `rustls::ClientConfig::builder()`. This builds a rustls client config.

The scanner marks both as unreachable from entry points, so they may be dead code or only reached indirectly.

**Things I left out**
- The `rustls::crypto::ring::default_provider().install_default()` calls (`lib.rs:603`, and `forwarder.rs:7746`, `9220` and `9329` in tests) only select a crypto provider. They don't open a session.
- The many `reqwest::Client` builders will also do TLS handshakes with whatever TLS backend reqwest was built with. I didn't check which backend that is, and I didn't report them as separate uses.
- The load of native root certificates (`hyper_client.rs:622`) reads trust anchors. It doesn't perform a cryptographic operation.

**Migration:** Nothing in the code needs replacing. The work is to upgrade the TLS stack (`rustls`, `reqwest`) to versions that support hybrid post-quantum key exchange, such as X25519MLKEM768. Certificate signatures stay classical until the servers you connect to change.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```