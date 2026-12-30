The repository is not ready for post-quantum cryptography, though its exposure is small. I found no direct use of RSA, ECDSA, Ed25519, ECDH or similar primitives in its own Rust code. The only quantum-vulnerable public-key use is TLS, which the code opens through rustls. TLS key exchange and server-certificate signatures are the part a quantum computer breaks. Nothing in the code configures a post-quantum key exchange or signature scheme, so whatever the TLS stack negotiates by default is what these connections get. I did not check the dependency versions.

I found these TLS uses:

- `src-tauri/src/utils/network.rs:54-57` builds a rustls `ClientConfig` with the `ring` provider and webpki root certificates.
- `src-tauri/src/utils/network.rs:77-85` builds the shared HTTP client (`NetworkManager::build_client`). It selects the rustls backend (line 78) and sets a preconfigured rustls config (line 85).
- `src-tauri/src/feat/clash.rs:139-143` opens a TLS session with `tokio_rustls::TlsConnector`. The config comes from the static at lines 17-18, which calls the builder at `network.rs:52`.
- `src-tauri/src/core/backup.rs:106-108` builds the WebDAV client with rustls. It also turns off certificate verification.
- `src-tauri/src/cmd/media_unlock_checker/mod.rs:16-21` builds a client with rustls. It also turns off certificate and hostname verification.

`src-tauri/src/config/encrypt.rs` uses AES-GCM, which is symmetric. I left it out because it isn't public-key cryptography.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 57], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [77, 85], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 143], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [106, 108], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [16, 21], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```