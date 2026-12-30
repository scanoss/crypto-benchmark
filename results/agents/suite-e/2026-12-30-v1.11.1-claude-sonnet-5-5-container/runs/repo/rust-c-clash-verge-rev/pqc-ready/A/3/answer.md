**Short answer: no.** This repository is not ready for post-quantum cryptography. The only public-key cryptography I found is TLS, and every use goes through rustls with the default `ring` provider. Nothing in the code configures post-quantum key exchange. The key exchange and certificate checks in those TLS sessions are the parts a quantum computer breaks. I'm assuming the default rustls setup uses classical key exchange (X25519, ECDHE) and classical certificate signatures (RSA, ECDSA). I didn't verify that against the dependency's code.

**TLS uses (each opens a TLS context or session):**
- `src-tauri/src/utils/network.rs:54-58` builds the shared rustls `ClientConfig` with the `ring` provider and the webpki root certificates.
- `src-tauri/src/utils/network.rs:77-78` builds the main reqwest client with the rustls backend. Lines 101-102 can turn off certificate and hostname checks.
- `src-tauri/src/feat/clash.rs:139-143` opens a raw TLS connection with `tokio_rustls::TlsConnector` and that shared config.
- `src-tauri/src/core/backup.rs:106-108` builds the WebDAV client with rustls and `danger_accept_invalid_certs(true)`, which switches off certificate validation.
- `src-tauri/src/cmd/media_unlock_checker/mod.rs:16-21` builds the media-check client with rustls. It also switches off certificate and hostname validation.

**What I found that isn't a claim:**
- **Updater:** `src-tauri/src/lib.rs:49-54` sets up `tauri_plugin_updater`. Its signature verification happens inside the plugin, and I didn't see a verify call in this repository's own code, so I haven't listed it.
- **SSH proxies:** `core/runtime_bundle.rs` only stages SSH private-key files for the proxy core. It doesn't call any SSH or key operation itself.
- **Symmetric and hash uses:** the repository also uses SHA-256 (`config/dns.rs`, `core/runtime_bundle.rs`) and AES-GCM (`config/encrypt.rs`). These aren't public-key cryptography, so they're outside what you asked for.

The `algorithm` field in the claims below is "unknown" because none of these calls names a specific algorithm.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 58], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [77, 78], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 143], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [106, 108], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [16, 21], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```