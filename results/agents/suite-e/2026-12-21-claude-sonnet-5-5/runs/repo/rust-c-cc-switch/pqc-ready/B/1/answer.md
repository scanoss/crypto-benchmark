**No, not fully assessed, but the inventory shows no direct use of quantum-vulnerable public-key algorithms.** It lists 56 findings, all in the project's own code. They are hashes (SHA-256), HMAC-SHA256, random number generation, and TLS setup through rustls. I found no RSA, ECDSA, Ed25519, ECDH, DH or DSA call, and the scanner assigned no "vulnerable" post-quantum status to any finding.

The one place where public-key cryptography is implied is TLS. Two calls open a TLS client context, and the TLS handshake they trigger uses key exchange and certificate signatures. In rustls these are classical (ECDHE, X25519, RSA or ECDSA certificates) unless configured otherwise, and a quantum computer breaks all of them. The code does not name the algorithm, so I list it as "unknown":
- `src-tauri/src/proxy/hyper_client.rs`, line 62: `HttpsConnectorBuilder::new()` with webpki roots.
- `src-tauri/src/proxy/hyper_client.rs`, line 625: `rustls::ClientConfig::builder()`.

Both findings are marked unreachable from the application, so this exposure may be limited.

I left out these findings:
- **Provider installs:** the `rustls::crypto::ring::default_provider().install_default()` calls (`lib.rs:603`, `forwarder.rs:7746`, `9220`, `9329`) select a crypto backend. They don't open a session.
- **Root-certificate loading:** `with_webpki_roots` and `load_native_certs` only load trust anchors.
- **Symmetric and hash uses:** SHA-256, HMAC and random number generation are not broken by a quantum computer at current key sizes.

Before relying on this, check which TLS versions and key-exchange groups the TLS configuration allows. Also check any dependency that does TLS or signing outside this inventory.

```json
{"claims": [{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 62], "algorithm": "unknown", "what": "protocol", "verdict": ""}, {"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": ""}]}
```