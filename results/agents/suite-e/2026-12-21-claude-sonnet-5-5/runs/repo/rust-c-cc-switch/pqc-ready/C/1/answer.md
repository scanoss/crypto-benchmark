**Short answer:** I found no direct use of RSA, ECDSA, Ed25519, ECDH, X25519 or DH in the project's own Rust code. The scanner reports 56 findings. They are all hashing (SHA-256), HMAC-SHA256, random number generation, or TLS setup.

**What is exposed:** the project opens TLS client connections through rustls and hyper-rustls. The TLS handshake uses classical public-key cryptography, namely an elliptic-curve key exchange and certificate signatures. A quantum computer breaks both. The code doesn't choose these algorithms itself, so I list them as "unknown". The two places that open a TLS context are:
- `src-tauri/src/proxy/hyper_client.rs` lines 62–63: `HttpsConnectorBuilder::new().with_webpki_roots()` builds an HTTPS connector that trusts the webpki root certificates.
- `src-tauri/src/proxy/hyper_client.rs` line 625: `rustls::ClientConfig::builder()` builds a TLS client configuration. It follows `load_native_certs()` on line 622, which loads the system root certificates.

The scanner marks both as unreachable from the application's entry points. I did not open the source to confirm that.

**What I did not count as a use:**
- The `rustls::crypto::ring::default_provider().install_default()` calls in `lib.rs` line 603 and in `forwarder.rs` lines 7746, 9220 and 9329. They only select the crypto backend, and three of the four are in tests.
- The SHA-256, HMAC-SHA256 and random number generator findings. A quantum computer does not break these in the way it breaks public-key cryptography, so they are out of scope.

**Readiness:** the code has no hand-written public-key operations to replace. The post-quantum work comes down to the TLS stack, which would need a rustls version and crypto provider that support hybrid post-quantum key exchange. I did not check which versions this project uses.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```