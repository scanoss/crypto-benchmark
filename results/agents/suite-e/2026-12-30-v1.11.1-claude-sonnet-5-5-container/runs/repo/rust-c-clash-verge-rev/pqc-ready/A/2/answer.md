**The repository is not ready for post-quantum cryptography.** Its quantum-vulnerable public-key use is TLS through rustls and reqwest, plus the Tauri updater's signature check. I found no post-quantum algorithms. I saw no direct calls to RSA, ECDSA, ECDH, Ed25519 or X25519 in the project's own code. Those algorithms are chosen inside the TLS libraries, so the claims below use "unknown" as the algorithm.

The uses I saw are:

- **`src-tauri/src/feat/clash.rs`, line 139:** a TLS client handshake through `tokio_rustls`. The TLS key exchange and the server certificate signatures it relies on are quantum-breakable.
- **`src-tauri/src/utils/network.rs`, lines 54–57:** builds the rustls client configuration with the `ring` provider and the webpki root certificates. This fixes the TLS protocol versions and the certificate verification.
- **`src-tauri/src/utils/network.rs`, lines 77–81:** the reqwest client is built with the rustls backend (`tls_backend_rustls`).
- **`src-tauri/src/cmd/media_unlock_checker/mod.rs`, lines 15–25:** a reqwest client using rustls TLS. It accepts invalid certificates.
- **`src-tauri/src/core/backup.rs`, lines 106–109:** a reqwest client for WebDAV using rustls TLS. It accepts invalid certificates.
- **`src-tauri/src/core/updater.rs`, line 586:** the Tauri updater's `check` call. The updater verifies update signatures with a public key, which is normally Ed25519 (minisign). The algorithm itself is not visible in the Rust source, so I could not confirm it.

I did not count the SHA-256 uses in `config/dns.rs` and `core/runtime_bundle.rs`. SHA-256 is a hash, and a quantum computer does not break it in the way it breaks public-key cryptography. I also did not count the SSH private-key staging in `runtime_bundle.rs`. It only copies key files and makes no cryptographic call.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 142], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 57], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [77, 81], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [15, 25], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [106, 109], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/core/updater.rs", "lines": [586, 587], "algorithm": "unknown", "what": "signature", "verdict": ""}
]}
```