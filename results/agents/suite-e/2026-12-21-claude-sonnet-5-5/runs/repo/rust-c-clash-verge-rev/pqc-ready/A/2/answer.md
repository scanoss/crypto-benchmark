The repository is not ready for post-quantum cryptography. Its only quantum-vulnerable public-key use is TLS, which it gets from rustls and reqwest. It has no post-quantum key exchange or signature configured anywhere I looked.

I found four places that open a TLS context. Each negotiates its key exchange and certificate signatures at run time. With the `ring` provider and `with_safe_default_protocol_versions()`, that means classical ECDHE (X25519 or secp256r1) and RSA/ECDSA/Ed25519 certificate signatures. Shor's algorithm breaks all of these.

- **`src-tauri/src/utils/network.rs:54-57`** builds a rustls `ClientConfig` with the `ring` provider and the webpki root certificates.
- **`src-tauri/src/feat/clash.rs:139-143`** opens a TLS session with `tokio_rustls::TlsConnector` using that config.
- **`src-tauri/src/cmd/media_unlock_checker/mod.rs:16-17`** builds a reqwest client with `use_rustls_tls()`.
- **`src-tauri/src/core/backup.rs:106-108`** builds a reqwest client with `use_rustls_tls()` for WebDAV.

The last two also set `danger_accept_invalid_certs(true)`. That disables certificate verification, which is a separate problem from quantum risk.

I did not report these, because quantum computers do not break them in the same way:
- `aes-gcm` and `sha2` are in `Cargo.toml`. `src-tauri/src/config/encrypt.rs` appears to use symmetric encryption. I did not read it, so I have not reported it.
- I found no direct RSA, ECDSA, Ed25519, X25519, ECDH, SSH or certificate-generation calls in the `.rs` files. My searches were pattern-based, so a call under an unusual name could have been missed.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 57], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 143], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [16, 17], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [106, 108], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"}
]}
```