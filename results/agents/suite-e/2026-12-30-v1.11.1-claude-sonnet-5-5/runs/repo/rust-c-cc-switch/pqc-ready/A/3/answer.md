**The repository is not ready for post-quantum cryptography.** Its only quantum-vulnerable public-key use is TLS, and that comes from rustls. The rustls version is 0.23 with the `ring` provider, and the code configures no post-quantum key exchange. Rustls negotiates X25519 or ECDHE, and checks certificate signatures with RSA or ECDSA. A quantum computer breaks both.

I did not run a full audit of every file. I searched the Rust sources for crypto crate names and algorithm names, and read the TLS code in `src-tauri/src/proxy/hyper_client.rs` and `src-tauri/src/proxy/http_client.rs`. I found no direct use of RSA, ECDSA, Ed25519, X25519 or ECDH, and no JWT signature verification. JWTs are only base64-decoded for their claims. The other crypto I saw is SHA-256 and the `hmac` dependency, which a quantum computer doesn't break in this way.

**Quantum-vulnerable uses:**
- **`hyper_client.rs`, lines 625–628:** this builds the global rustls `ClientConfig` and `TlsConnector`. It loads root certificates from webpki and the system store.
- **`hyper_client.rs`, lines 431–434:** a TLS handshake to the upstream HTTPS server.
- **`hyper_client.rs`, lines 537–540:** a TLS handshake to an HTTPS proxy.
- **`http_client.rs`, lines 360–361, 231 and 312:** the reqwest client is built with the `rustls-tls` feature (`src-tauri/Cargo.toml` line 44), so its HTTPS requests also use TLS. Line 231 and line 312 build the loopback and no-proxy clients. Loopback URLs are usually plain HTTP, so those two may not use TLS in practice. I'm not claiming them.

The `install_default` calls at `lib.rs:603` and `forwarder.rs` lines 7746, 9220 and 9329 only choose the rustls crypto provider. They don't perform a cryptographic operation, so I'm not claiming them.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 628], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 434], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 540], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/http_client.rs", "lines": [360, 361], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```