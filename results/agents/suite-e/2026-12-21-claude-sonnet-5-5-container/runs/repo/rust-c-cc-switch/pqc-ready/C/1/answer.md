The repository is not ready for post-quantum cryptography. It has no application-level public-key code of its own, but its TLS clients negotiate classical key exchange and certificate signatures, which a quantum computer breaks.

I found no use of RSA, ECDSA, Ed25519, X25519, ECDH or DH in the project's Rust files. The inventory has 56 findings. The other 54 are SHA-256, HMAC-SHA256 and random-number generation, and none of them is public-key. None of the 56 is flagged as quantum-vulnerable.

The public-key exposure is in TLS, through `rustls` and `hyper-rustls`, with the `ring` crypto provider:
- **`src-tauri/src/proxy/hyper_client.rs`, lines 62–63:** `HttpsConnectorBuilder` is built with the bundled web PKI root certificates. It opens TLS sessions.
- **`src-tauri/src/proxy/hyper_client.rs`, line 625:** `rustls::ClientConfig::builder()` creates a TLS client configuration. The root certificates are loaded just above it.
- **Not listed as claims:**
  - The `install_default()` calls at `src-tauri/src/lib.rs:603` and in the tests at `forwarder.rs` lines 7746, 9220 and 9329 only select the crypto provider.
  - Loading certificates at `hyper_client.rs:622` parses a trust store but performs no signature operation.

The scanner marks all of these TLS findings as unreachable from the application's entry points. The rustls and `ring` versions in use don't offer a post-quantum key exchange by default. Because the key exchange and server-certificate signatures are classical, a recorded session could later be decrypted, and the authentication could be forged. Migrating means moving to a rustls provider that offers a hybrid post-quantum key exchange such as X25519MLKEM768.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```