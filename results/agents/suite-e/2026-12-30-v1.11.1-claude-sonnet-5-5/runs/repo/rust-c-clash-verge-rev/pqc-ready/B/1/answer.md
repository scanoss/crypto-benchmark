The inventory shows no direct use of quantum-vulnerable public-key cryptography in the project's Rust code. It does show three TLS uses, and those use public-key cryptography indirectly.

The Rust code uses these primitives, and none of them is broken by a quantum computer:
- SHA-256 hashing: `dns.rs:48` and `runtime_bundle.rs:121`.
- AES-256-GCM: `encrypt.rs:20` and `encrypt.rs:36`.
- Random number generation through `getrandom`.

The three TLS uses are:
- `src-tauri/src/feat/clash.rs:143`: a `tokio_rustls` `TlsConnector.connect`. The inventory doesn't fix the key exchange or the signature algorithm. A TLS 1.2 or 1.3 handshake normally uses ECDHE or X25519 for key exchange and RSA or ECDSA for the server certificate. Both are quantum-breakable.
- `src-tauri/src/utils/network.rs:54`: a `rustls` `ClientConfig::builder_with_provider` that uses the `ring` crypto provider. The inventory lists this one call twice, as two findings. I report it once. The `ring` provider has no post-quantum key exchange, so the handshake is classical.

The inventory doesn't say which cipher suites or groups are negotiated, so I can't name the exact algorithms. I report the algorithm as "unknown" and give no verdict.

The `.mjs` scripts only hash with SHA-256 and generate random values. They are also outside the Rust scope.

**Readiness:** The project has no key generation, signing or key agreement of its own to migrate. Its only exposure is TLS through `rustls` with the `ring` provider. That means classical key exchange and certificate signatures, so it isn't post-quantum ready. To fix it, switch to a provider that offers a hybrid post-quantum key exchange, and confirm that in the code.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```