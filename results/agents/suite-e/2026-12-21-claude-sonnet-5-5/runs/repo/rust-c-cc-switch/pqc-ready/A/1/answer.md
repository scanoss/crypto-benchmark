**The repository is not ready for post-quantum cryptography.** Its only quantum-vulnerable public-key use is TLS client sessions made with rustls.

I found no direct RSA, ECDSA, Ed25519, X25519, ECDH or DH calls in the project's own `.rs` files. I did not check `Cargo.toml` or look for other TLS use, such as `reqwest` clients or the OAuth flows. So this list may be incomplete.

The TLS handshake uses classical key exchange and certificate signatures, which a quantum computer breaks. I found no sign of a post-quantum or hybrid key-exchange configuration.

- `src-tauri/src/proxy/hyper_client.rs:431-434` opens a TLS client session to the target host.
- `src-tauri/src/proxy/hyper_client.rs:537-540` opens a TLS client session to an HTTPS proxy.
- `src-tauri/src/proxy/hyper_client.rs:625-628` builds the rustls client config, with root certificates and no client auth. The code at lines 618-623 loads the root certificates (webpki and native). The config is used for the two sessions above.

The other crypto I found is not broken by a quantum computer, so I left it out of the claims. It is SHA-256 hashing and HMAC-SHA256, used in places such as `services/s3.rs`, `services/coding_plan.rs` and `services/workbuddy_account/quota.rs`. The `rustls::crypto::ring::default_provider().install_default()` calls only install the crypto provider, so I didn't count them either.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 434], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 540], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 628], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"}
]}
```