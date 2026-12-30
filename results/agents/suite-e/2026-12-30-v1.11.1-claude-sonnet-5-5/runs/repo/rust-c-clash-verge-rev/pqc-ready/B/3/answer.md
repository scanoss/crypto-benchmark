The repository has no direct use of public-key cryptography. It does open TLS sessions, and those are quantum-vulnerable unless the key exchange is post-quantum. The inventory has 19 findings, all in the project's own code. The scanner doesn't show which key exchange or certificate algorithms these sessions negotiate.

**TLS sessions.** Three findings open TLS sessions through rustls or tokio-rustls. A normal TLS handshake uses ECDH or X25519 for key exchange and RSA or ECDSA certificates for authentication. A quantum computer breaks both.
- `src-tauri/src/feat/clash.rs`, line 143: `connector.connect(server_name, stream)` via tokio-rustls.
- `src-tauri/src/utils/network.rs`, line 54: `rustls::ClientConfig::builder_with_provider(...)`. It is built with the `ring` default provider, which sets the cipher suites and key-exchange groups.
- `src-tauri/src/utils/network.rs`, line 54: `rustls::crypto::ring::default_provider()`. This is the same line as the previous finding. I list it as a separate finding for the provider.

I report the two `network.rs` findings as one use, because they are one call on one line. The scanner reports no post-quantum hybrid key exchange. The `ring` provider doesn't offer one either, as far as I know. That knowledge doesn't come from the tools.

**Not affected.** The rest of the inventory is not broken by a quantum computer:
- AES-256-GCM (2 findings) is symmetric. It stays strong against quantum attacks.
- SHA-256 (7 findings) is a hash, so it is also not broken.
- CSPRNG calls (6 findings), such as `getrandom` for nonces in `config/encrypt.rs`, are random-number generation.
- The scanner found no RSA, ECDSA, Ed25519, X25519, DH or DSA calls in the code.

**Readiness.** The exposure is limited to the TLS sessions: downloading packages and testing connections. The fix is to use a TLS provider that supports a hybrid post-quantum key exchange, such as X25519MLKEM768. Certificate signatures would still be classical.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```