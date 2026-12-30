**The repository is not ready for post-quantum cryptography.** Every public-key use I found is TLS, and the TLS stack here (rustls with the `ring` provider) is classical. It uses ECDHE/X25519 key exchange and RSA/ECDSA certificate signatures, and the code configures no post-quantum key exchange. A quantum computer breaks all of these.

The project has no direct calls to RSA, ECDSA, Ed25519 or DH. It also has no certificate parsing or SSH client code. `aes-gcm` and `sha2` are listed in `Cargo.toml`, but they are symmetric or hash primitives and are not in scope. The algorithm is not fixed at the call site, so I labelled each claim "unknown".

Uses of TLS (an ECDHE key exchange plus certificate signatures):
- **`src-tauri/src/utils/network.rs:52-58`** builds the rustls `ClientConfig` with the `ring` provider and webpki roots.
- **`src-tauri/src/utils/network.rs:77-86`** builds the reqwest client with the rustls TLS backend, plus a preconfigured rustls config as a fallback.
- **`src-tauri/src/feat/clash.rs:139-144`** opens a `tokio_rustls::TlsConnector` handshake to time HTTPS connections.
- **`src-tauri/src/cmd/media_unlock_checker/mod.rs:16-22`** builds a reqwest client with rustls. It accepts invalid certificates and hostnames, so it also skips certificate verification.
- **`src-tauri/src/core/backup.rs:105-109`** builds the WebDAV client with rustls. It also accepts invalid certificates.

Other `reqwest` clients are created without explicit rustls calls. I didn't list them, because the code there doesn't show the TLS setup.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [52, 58], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [77, 86], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 144], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [16, 22], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [105, 109], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```