**The repository is not ready for post-quantum cryptography.** I found no post-quantum algorithms. Every public-key use I saw is a TLS or updater call that depends on classical key exchange or signatures, which a quantum computer breaks. The project has no direct calls to RSA, ECDSA, Ed25519 or X25519. All of the uses sit behind rustls/reqwest and the Tauri updater plugin, so the algorithms in use are fixed by those libraries and not by this code.

I didn't read the dependency source or lockfile. The algorithm is therefore "unknown" in every claim, and the Tauri updater and the loopback server (`utils/server.rs`) rest on inference.

**TLS contexts (the handshake uses ECDHE/X25519 key exchange and certificate signatures):**
- `src-tauri/src/utils/network.rs:52-59` builds a rustls `ClientConfig` with the `ring` provider and webpki root certificates.
- `src-tauri/src/utils/network.rs:77-86` builds the reqwest client with the rustls backend and a preconfigured TLS config, for subscription downloads.
- `src-tauri/src/cmd/media_unlock_checker/mod.rs:16-22` builds a rustls reqwest client. It also disables certificate and hostname verification.
- `src-tauri/src/core/backup.rs:106-108` builds a rustls reqwest client for WebDAV backup. It also disables certificate verification.
- `src-tauri/src/feat/clash.rs:139-143` runs a TLS handshake with `TlsConnector::connect` to time the connection.

**Update signature verification:**
- `src-tauri/src/core/updater.rs:292` and `:587` call the Tauri updater `check()`. The plugin fetches the update over TLS and checks its signature, which is minisign/Ed25519. I didn't read the plugin code, so that algorithm is inferred.

**Not counted:**
- AES-256-GCM in `config/encrypt.rs` and SHA-256 in `config/dns.rs` and `core/runtime_bundle.rs` are symmetric or hash operations. They aren't broken by a quantum computer in the way public-key cryptography is.
- `utils/server.rs:124` makes only a plain HTTP request to the loopback address, so it uses no cryptography.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 58], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [77, 86], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [16, 22], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [106, 108], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 143], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/core/updater.rs", "lines": [292, 292], "algorithm": "Ed25519", "what": "signature", "verdict": ""},
{"component": "", "file": "src-tauri/src/core/updater.rs", "lines": [586, 587], "algorithm": "Ed25519", "what": "signature", "verdict": ""}
]}
```