**Findings.** The project has no code of its own for key exchange, signatures or certificates. All public-key work happens inside rustls (with the `ring` provider) and the webpki root store. The source never names an algorithm, so each claim has the algorithm "unknown". I could not tell from the calls whether any negotiated algorithm is outside P-384, RSA-3072, ML-KEM or ML-DSA. The `rustls::crypto::ring::default_provider()` calls in `lib.rs` and `forwarder.rs` only install a provider. I did not count them as uses.

Verdicts for the three TLS claims:

| Verdict | Claims | Reason |
|---|---|---|
| allowed | The root-store certificate load | It parses certificates but fixes no algorithm. |
| flagged | The three TLS sessions (two `connect` calls and the hyper connector) | The `ring` provider's default suites negotiate X25519/ECDSA-P256/RSA-style algorithms. They are non-PQ and not in the allowed set, but the source does not pin them. |

The project also makes SHA-256 and HMAC-SHA256 calls, for example in `Sha256::digest` and the S3 and Volcengine request signing. These are symmetric or hash operations, not public-key ones, so I left them out of the inventory.

**Plan, before any change:**
1. Choose the rustls `CryptoProvider` for the TLS clients. Set explicit key-exchange groups and signature schemes in `ClientConfig`, rather than relying on the `ring` defaults.
2. Move key exchange to a hybrid group or ML-KEM when rustls and the provider support it. Server support will limit this, so keep a fallback.
3. Test the TLS clients (`hyper_client.rs`, and reqwest with `rustls-tls`) against the real endpoints. Re-audit afterwards.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 66], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [618, 628], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 434], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 540], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```