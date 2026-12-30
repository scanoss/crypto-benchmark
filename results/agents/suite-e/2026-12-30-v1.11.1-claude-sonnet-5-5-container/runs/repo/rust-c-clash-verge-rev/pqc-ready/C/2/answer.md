**Not ready.** The project has no direct use of RSA, ECDSA, Ed25519, X25519 or ECDH. The scanner's 15 algorithm findings are AES-256-GCM, SHA-256 and CSPRNG. None of those is public-key cryptography.

The project does open TLS sessions with rustls. A TLS handshake negotiates its key exchange and checks the server's certificate signature, and both are classical public-key operations that a quantum computer breaks. rustls with the `ring` provider has no post-quantum key exchange by default. I did not check the rustls version or any feature flags.

I found two TLS client call sites in the project's own code, and the scanner reports both:
- `src-tauri/src/utils/network.rs:54` builds a rustls `ClientConfig` with the `ring` provider and the webpki root certificates. Downloads go through this config.
- `src-tauri/src/feat/clash.rs:143` connects with `tokio_rustls::TlsConnector::connect`.

The scanner did not report these other TLS clients. They are reqwest clients that use rustls:
- `src-tauri/src/cmd/media_unlock_checker/mod.rs:17`
- `src-tauri/src/core/backup.rs:106`
- `src-tauri/src/utils/network.rs:78`

I did not read the code around those three lines, so I did not make claims for them. They would add the same TLS exposure.

These sites also accept invalid certificates. That is a separate security problem from the quantum one.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```