**The repository is not ready for post-quantum cryptography.** It doesn't implement any public-key algorithm itself. All of its quantum-vulnerable use comes from TLS sessions, which use rustls through reqwest and tokio-rustls. The key exchange and certificate signatures in those sessions are classical (ECDHE/X25519 and RSA/ECDSA). I can't see the exact algorithms from this code. They come from the rustls `ring` provider's defaults and from whatever the servers negotiate, so I marked the algorithm "unknown". Nothing in the code configures a post-quantum or hybrid key exchange. A TLS client that does offer one would have to get it from the provider or a rustls upgrade.

TLS sessions and clients found:
- `src-tauri/src/feat/clash.rs:139-144`: opens a TLS connection with `tokio_rustls::TlsConnector`. It uses the config built in `utils/network.rs`.
- `src-tauri/src/utils/network.rs:52-58`: builds the rustls `ClientConfig` with the `ring` provider and webpki roots. Certificate verification is on.
- `src-tauri/src/utils/network.rs:77-109`: builds the reqwest client on the rustls backend. It can optionally accept invalid certificates and hostnames.
- `src-tauri/src/core/backup.rs:106-119`: builds the reqwest rustls client for WebDAV backup. It accepts invalid certificates.
- `src-tauri/src/cmd/media_unlock_checker/mod.rs:16-27`: builds the reqwest rustls client. It accepts invalid certificates and hostnames.
- `src-tauri/src/feat/icon.rs:92`: `reqwest::get` on a URL, which opens a TLS session when the URL is https.

I did not report these:
- The `ClientBuilder` in `src-tauri/src/utils/server.rs:124` looks like a local request, so I left it out.
- The SHA-256 uses (`config/dns.rs`, `core/runtime_bundle.rs`) and AES-256-GCM (`config/encrypt.rs`) are not public-key cryptography. A quantum computer doesn't break them in the way the question asks about.
- `core/runtime_bundle.rs` only stages SSH private-key files for the proxy core. It makes no cryptographic call.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 144], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [52, 58], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [77, 109], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [106, 119], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [16, 27], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/feat/icon.rs", "lines": [92, 92], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```