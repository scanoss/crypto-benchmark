**Findings**

This is a Tauri desktop app (cc-switch). It has no code of its own for key exchange, signatures or certificates. All public-key work happens inside rustls (with the `ring` provider) when the app makes TLS connections.

- **TLS client contexts.** The app opens TLS through `hyper_rustls` and `tokio_rustls`. The source never names a key-exchange or signature algorithm. The negotiated algorithms (for example ECDHE with X25519 or P-256, and RSA or ECDSA server certificates) come from rustls defaults and the server. I set the algorithm to "unknown" and flagged these claims, because I can't show from the code that they stay within P-384, RSA-3072, ML-KEM or ML-DSA. Rustls defaults normally include X25519, which is not on your allowed list.
- **Certificate handling.** `hyper_client.rs:618-623` builds a root store from the webpki roots and the system's native certificates. This parses X.509 certificates, and it fixes no algorithm, so I flagged it as "unknown".
- **Hashes and MACs.** The code uses SHA-256 and HMAC-SHA-256 in many places: PKCE challenges, S3 request signing, and content digests. These aren't public-key algorithms, so I left them out of the claims. Say so if you want them inventoried.
- **Not found.** I found no RSA, ECDSA, Ed25519, ECDH or DH calls, no SSH code and no post-quantum algorithms. The `id_ed25519` string in `deeplink/tests.rs` is only test data.

**Plan (no changes made)**

1. Pin the rustls `ClientConfig` to explicit key-exchange groups. Use ML-KEM hybrids once the `ring` provider supports them, or switch to `aws-lc-rs`. Doing this also removes the implicit X25519.
2. Keep P-384 and RSA-3072 or larger as the only accepted signature schemes. Third-party servers decide the certificate type, so full enforcement may not be possible. If it isn't, document the exception.
3. Do the same for the `HttpsConnectorBuilder` and `reqwest` clients, which use the default provider.
4. Add a test that checks which groups the client offers.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 66], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [618, 623], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 628], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/lib.rs", "lines": [603, 603], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```