No, the repository isn't ready for post-quantum cryptography. It has no post-quantum algorithms. Its public-key use is all TLS, and that comes from the default `rustls` (ring provider) and `reqwest` setups. I found no explicit RSA, ECDSA, Ed25519 or ECDH calls in the project's own code.

I only searched the project's own `.rs` files and `Cargo.toml` files. The TLS handshakes use classical key exchange and certificate signatures, and Shor's algorithm breaks both. I list four places where the code opens a TLS context or session. Each is a claim in the block below.

- **`src-tauri/src/feat/clash.rs:139-143`:** a `tokio_rustls::TlsConnector` performs a TLS handshake in the delay test.
- **`src-tauri/src/utils/network.rs:52-57`:** this builds a `rustls::ClientConfig` with the ring provider and webpki root certificates.
- **`src-tauri/src/core/backup.rs:106-108`:** the WebDAV backup client uses `reqwest` with `use_rustls_tls()`. It also sets `danger_accept_invalid_certs(true)`, so it doesn't validate server certificates.
- **`src-tauri/src/cmd/media_unlock_checker/mod.rs:16-21`:** this `reqwest` client uses `use_rustls_tls()`. It also accepts invalid certificates and hostnames.

The algorithm is "unknown" in each claim. The call doesn't name a cipher suite or key-exchange group, so I can't say which public-key algorithm the handshake negotiates.

Other findings:
- **`reqwest::ClientBuilder::new()...build()` at `src-tauri/src/utils/server.rs:124`:** I didn't report it. I didn't confirm that it opens TLS, because it appears to be a local check.
- **SHA-256:** the code hashes with SHA-256 at `src-tauri/src/config/dns.rs:48` and `src-tauri/src/core/runtime_bundle.rs:121`. Quantum computers don't break SHA-256 in the way they break public-key cryptography, so I left these out.
- **Updater dependency:** `Cargo.toml` lists `tauri-plugin-updater`. It verifies update signatures, which are probably minisign (Ed25519), but I saw no call to it in this project's Rust source. I haven't reported it.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 143], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [52, 57], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [106, 108], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [16, 21], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```