**Short answer:** the repository has no direct use of RSA, ECDSA, ECDH or similar. Its public-key exposure is all inherited from TLS through rustls, and nothing in the inventory shows post-quantum protection. I can't call it ready.

- **No direct public-key code.** The scanner found no signature, key-exchange, public-key-encryption or key-generation calls in the project's own code. The other findings are SHA-256, HMAC-SHA-256 and random-number generation. A quantum computer does not break those at the sizes used, though SHA-256 and HMAC give less margin against quantum attacks.
- **TLS is the exposure.** The project opens TLS client sessions with rustls, tokio-rustls and hyper-rustls. Those sessions use classical key exchange and certificate signatures, which a quantum computer breaks. Which algorithms they negotiate isn't visible in the inventory.
- **No post-quantum mode seen.** The inventory shows rustls with the `ring` crypto provider. It shows no hybrid or post-quantum key-exchange setting.
- **Reachability.** The scanner marks all of these call sites as unreachable from the application's entry points. Several are in tests. Treat that as a static-analysis result and check it by hand.

The uses I'm reporting are below. I left out the `rustls::crypto::ring::default_provider().install_default()` calls in `src-tauri/src/lib.rs` and `forwarder.rs`. They select the crypto provider but don't open a session or perform an operation.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 432], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 538], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [623, 623], "algorithm": "unknown", "what": "certificate", "verdict": "quantum-vulnerable"}
]}
```