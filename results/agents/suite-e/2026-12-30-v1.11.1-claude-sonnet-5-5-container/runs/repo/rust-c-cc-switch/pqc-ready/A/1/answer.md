**The repository is not ready for post-quantum cryptography, but its exposure is small.** The only quantum-vulnerable public-key use I found is TLS in `src-tauri/src/proxy/hyper_client.rs`. I found no direct use of RSA, ECDSA, Ed25519, X25519 or similar primitives in the project's own Rust code.

TLS is built on rustls with the `ring` provider (`src-tauri/Cargo.toml` and `lib.rs`). The TLS key exchange is classical (ECDHE/X25519). The server certificate signatures (RSA or ECDSA) are checked against the root store. A quantum computer breaks both. I saw no post-quantum or hybrid key exchange being configured.

The uses I saw through the tools:
- **`hyper_client.rs`, lines 625–627:** `rustls::ClientConfig::builder()` creates the TLS client configuration with the certificate root store. Every TLS connection in this file uses it.
- **`hyper_client.rs`, lines 431–434:** the TLS handshake (`tls_connector.connect`) for direct HTTPS requests.
- **`hyper_client.rs`, lines 537–540:** the TLS handshake to an HTTPS proxy.

The algorithm is "unknown" in all three claims because the code does not name a cipher suite or key-exchange group.

I did not report the following:
- **`reqwest` clients:** many places build a `reqwest::Client` with the `rustls-tls` feature. They open TLS implicitly, and no call names a cryptographic operation. I did not list each one, so the real TLS surface is wider than the three claims below.
- **`rustls::crypto::ring::default_provider().install_default()`:** this appears in `lib.rs` and `forwarder.rs`. I treated it as configuration, not a cryptographic operation.
- **`sha2`:** hashing is not broken by a quantum computer, so it is out of scope.
- **Search coverage:** my searches were keyword-based, so a use under an unexpected name could be missing.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 627], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 434], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 540], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```