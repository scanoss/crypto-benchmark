I found no explicit key exchange, signature or certificate code in the project's own Rust files. The only public-key cryptography is TLS, and every TLS call leaves the algorithms to the library, so each one is `unknown` and I flagged all of them. No files were changed.

**Inventory (TLS client contexts through rustls)**
- `src-tauri/src/utils/network.rs:54-57`: builds a `rustls::ClientConfig` with the `ring` provider, the safe default protocol versions and webpki root certificates. The key exchange and signature algorithms come from the provider and the server. This is flagged.
- `src-tauri/src/utils/network.rs:77-78`: the reqwest client is built with the rustls backend. This is flagged.
- `src-tauri/src/feat/clash.rs:139-143`: `tokio_rustls::TlsConnector` opens a TLS session using the shared config. This is flagged.
- `src-tauri/src/cmd/media_unlock_checker/mod.rs:16-21`: the reqwest client uses rustls and turns off certificate and hostname checks. This is flagged.
- `src-tauri/src/core/backup.rs:106-108`: the WebDAV reqwest client uses rustls and turns off certificate checks. This is flagged.

Other findings:
- `src-tauri/src/utils/network.rs:99-103` and `src-tauri/src/config/prfitem.rs:266` can also turn off certificate validation, depending on a user option. That is a configuration choice, not a separate cryptographic call, so I didn't count it as a use.
- Symmetric and hash code is outside the public-key question, so I left it out of the claims. It is AES-256-GCM in `config/encrypt.rs` and SHA-256 in `config/dns.rs:48` and `core/runtime_bundle.rs:121`. Neither is affected by a quantum attack.

**Plan (not started)**
1. Pin the `rustls` crypto provider's key-exchange groups. Prefer a hybrid ML-KEM group if the provider offers one, and otherwise P-384 only. Remove X25519 and P-256.
2. Restrict the accepted signature algorithms to ECDSA P-384 and RSA with at least 3072 bits. Move to ML-DSA once rustls supports it.
3. Stop disabling certificate validation by default in the media-unlock and WebDAV clients. Keep it only as an explicit user option.
4. Add a test that checks which groups and signature algorithms the TLS config offers.
5. The core and the remote servers pick their own algorithms, so I can't confirm what they use from this repository.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 57], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [77, 78], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [16, 21], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [106, 108], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```