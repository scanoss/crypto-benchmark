I found no key exchange, signature or certificate calls in the Rust source, so there is nothing to flag as a non-allowed public-key algorithm. The inventory has 19 findings. I took 8 from the Rust files and left out the JavaScript `.mjs` scripts, which are out of scope. I didn't open the files. Everything below comes from the inventory's findings.

**Key exchange, signatures, certificates**
- There are two TLS protocol uses, both through rustls. In `src-tauri/src/utils/network.rs:54`, the `ClientConfig` is built with the ring provider and the webpki root store. In `src-tauri/src/feat/clash.rs:143`, `tokio_rustls` `TlsConnector.connect` opens a TLS session.
- Neither call names a key-exchange group, signature algorithm or certificate type. The negotiated algorithms are chosen by the rustls ring defaults at runtime, so the scan can't tell me what they are. They would typically be X25519 or P-256 key exchange with ECDSA or RSA certificates. That's an expectation I haven't verified, and those would be flagged if confirmed. I mark both claims as algorithm "unknown" and verdict "flagged", because they can't be shown to be P-384, RSA-3072, ML-KEM or ML-DSA.
- The scan found no keys, certificate parsing or signing calls.

**Other crypto in the Rust code**

These aren't public-key algorithms, so I mark them "allowed" and have left them out of the flagged set:
- SHA-256 hashing: `config/dns.rs:48` and `core/runtime_bundle.rs:121`.
- AES-256-GCM: `config/encrypt.rs:20` and `:36`.
- Random number generation through `getrandom`: `encrypt.rs:23`, `owner_identity.rs:172`, `service.rs:109`, `dirs.rs:163` and `server.rs:348`.

I haven't included these in the claims block, which is limited to key exchange, signatures and certificates.

**Plan (nothing changed yet)**
1. Find out which cipher suites and groups the rustls ring provider negotiates. Check the `Cargo.toml` features and any custom `CryptoProvider` settings.
2. Pin the key-exchange groups and signature schemes explicitly. Allow P-384, and ML-KEM hybrids where the provider supports them. Drop X25519 and P-256 if policy requires.
3. Move to a provider with ML-KEM support, such as aws-lc-rs, and check that servers accept it.
4. Check which root certificates the webpki store trusts and which signature algorithms they use. Most roots use RSA-2048 or P-256, which are outside the allowed set. Those can't be changed from this project alone.
5. Leave SHA-256 and AES-256-GCM as they are. They are quantum-safe enough for now.
6. Add a test that records the negotiated group and signature scheme.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```