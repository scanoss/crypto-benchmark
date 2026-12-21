**No, this repository is not ready for post-quantum cryptography.** It makes no direct calls to RSA, ECDSA, Ed25519 or X25519. Every use of quantum-vulnerable public-key cryptography is TLS or a signature check done through a library, and the repository has no post-quantum configuration. I only searched for crypto crates and calls by name, so I may have missed a use that goes through a library without matching my patterns.

The uses I found:
- **`src-tauri/src/feat/clash.rs:139-143`** opens a TLS handshake with `tokio_rustls::TlsConnector::connect`. This is the delay test for HTTPS URLs. TLS key exchange and server authentication use public-key algorithms such as ECDHE and RSA or ECDSA certificates, and a quantum computer breaks them. The code does not fix the algorithm, so I report it as "unknown".
- **`src-tauri/src/utils/network.rs:52-57`** builds the rustls client config. It uses the `ring` provider, the webpki root certificates and the default protocol versions. Nothing selects a post-quantum key exchange.
- **`src-tauri/src/utils/network.rs:77-112`** builds the `reqwest` client with the rustls backend. This is the general HTTP client for profile and network requests.
- **`src-tauri/src/cmd/media_unlock_checker/mod.rs:16-25`** builds a `reqwest` client with `use_rustls_tls()`. It accepts invalid certificates.
- **`src-tauri/src/core/backup.rs:106-108`** builds a rustls `reqwest` client for WebDAV backups. It also accepts invalid certificates.
- **`src-tauri/src/core/updater.rs:116`** calls `update.verify(&bytes)` on the downloaded updater package. The Tauri updater signature check is, as far as I know, Ed25519 (minisign). I did not see that in this repository's code, so I report it as "unknown".

Two other findings are not quantum issues but are worth fixing. Several of these clients turn off certificate checks with `danger_accept_invalid_certs`, which removes TLS server authentication. The media-unlock, WebDAV and optional profile-import clients do this.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 143], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [52, 57], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [77, 112], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [16, 25], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [106, 108], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/core/updater.rs", "lines": [116, 116], "algorithm": "unknown", "what": "signature", "verdict": ""}
]}
```