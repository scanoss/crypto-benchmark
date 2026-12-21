**The repository is not ready for post-quantum cryptography.** Every public-key use I found is TLS, and the TLS stacks (rustls with the ring provider, via reqwest) are classical-only. TLS uses RSA or ECDSA certificates and ECDHE key exchange, which a quantum computer breaks. I saw no post-quantum configuration in the code.

The project's own code makes no direct calls to RSA, ECDSA, Ed25519, X25519 or similar primitives. Its other crypto is SHA-256 hashing (`config/dns.rs`, `core/runtime_bundle.rs`), which a quantum computer does not break.

I found six TLS uses:
- **Raw rustls TLS connection** (`feat/clash.rs:139-144`): a TLS handshake that checks the server certificate against the webpki roots.
- **rustls client configuration** (`utils/network.rs:52-59`): it builds a client config on the ring crypto provider with the default protocol versions and the webpki root certificates.
- **reqwest rustls client** (`utils/network.rs:77-112`): the HTTP client used for profile downloads and similar requests.
- **Media-unlock reqwest client** (`cmd/media_unlock_checker/mod.rs:16-27`): it also turns off certificate and hostname checks.
- **WebDAV backup client** (`core/backup.rs:106-108`): it also turns off certificate checks.
- **Self-update check** (`core/updater.rs:292`): the Tauri updater's `check()` runs over HTTPS. The updater also verifies a signature on the download, but that verification happens inside the dependency. I didn't see its algorithm or call in this project's code, so I list only the HTTPS check.

I left out the plain HTTP client in `utils/server.rs:124`, because I saw no `https` or TLS use there.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 144], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [52, 59], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [77, 112], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [16, 27], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [106, 108], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/core/updater.rs", "lines": [292, 292], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```