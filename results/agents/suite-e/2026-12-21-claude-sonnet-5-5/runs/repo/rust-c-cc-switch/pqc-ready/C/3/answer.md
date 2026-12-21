**No, the repository isn't ready, but its exposure is small.** The inventory has 56 findings, and none of them is a direct use of RSA, ECDSA, Ed25519, ECDH, X25519 or DH.

- **Symmetric and hash uses:** SHA-256, HMAC-SHA256 and CSPRNG calls. A quantum computer doesn't break these in the way it breaks public-key crypto.
- **TLS client setup:** the only public-key exposure is TLS through `rustls` and `hyper-rustls`. A TLS handshake negotiates its key exchange and verifies certificates with classical algorithms. I didn't see which cipher suites or key-exchange groups are configured, so I'm inferring this from the TLS use, not from a visible call.
  - `src-tauri/src/proxy/hyper_client.rs` lines 62–63: `HttpsConnectorBuilder` with webpki roots.
  - `src-tauri/src/proxy/hyper_client.rs` lines 625–625: `rustls::ClientConfig::builder()`, which builds the TLS client configuration.
- **Not claimed:**
  - The `rustls::crypto::ring::default_provider().install_default()` calls (`lib.rs:603` and three in `forwarder.rs` tests) only install the crypto provider. They don't open a session.
  - The native certificate loading at `hyper_client.rs:622` only loads root certificates, so I didn't claim it either.
- **Reachability:** the scanner marks all of these as unreachable from the application's entry points. The real exposure may therefore be lower, or it may sit in code the scanner couldn't trace.

To migrate, check whether the `rustls` version in use supports hybrid post-quantum key exchange (X25519 with ML-KEM). Certificate signatures would stay classical for now.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```