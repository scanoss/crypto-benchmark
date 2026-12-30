**The repository is not ready for post-quantum cryptography.** I found no public-key code of its own, such as RSA, ECDSA or Ed25519. The only quantum-vulnerable use is TLS. Every TLS client here goes through rustls, directly or through reqwest, and its handshake uses classical key exchange (ECDHE/X25519) and certificate signatures. A quantum computer breaks both.

I did not confirm which key-exchange groups the rustls `ring` provider enables, or whether any hybrid post-quantum group is on. Nothing in the project's code selects one.

The scanner's other findings are SHA-256, AES-256-GCM and random number generation. These are not broken by a quantum computer in the way public-key cryptography is, so I left them out.

TLS uses:
- `src-tauri/src/utils/network.rs:54` builds the rustls client config with the `ring` provider and the webpki root store. It is reachable from `download_package`.
- `src-tauri/src/feat/clash.rs:143` calls `connector.connect(...)`, which performs a TLS handshake. The scanner marks it unreachable.
- `src-tauri/src/utils/network.rs:78` selects the rustls backend for the reqwest client. I found it by text search; the scanner did not list it.
- `src-tauri/src/core/backup.rs:107` calls `.use_rustls_tls()` on a reqwest client. I found it by text search.
- `src-tauri/src/cmd/media_unlock_checker/mod.rs:17` calls `.use_rustls_tls()` on a reqwest client. I found it by text search.

`src-tauri/src/core/runtime_bundle.rs` stages SSH private-key files for the mihomo core (a proxy core run as a separate program). It only copies key files and does no cryptographic operation, so I did not count it.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [78, 78], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [107, 107], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [17, 17], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```