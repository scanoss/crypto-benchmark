I found no key exchange, signature or public-key calls in this Rust code. The scanner reported 56 findings in total. 48 are hashes, HMACs and random-number generators (SHA-256, HMAC-SHA256, CSPRNG). Those aren't public-key algorithms, so I left them out of the claims.

The other 8 findings open TLS contexts or load certificates through rustls and hyper-rustls. None of them names a key-exchange or signature algorithm in the code. The algorithm is chosen inside the rustls `ring` provider and by the server certificates, so I recorded it as "unknown". I marked these "allowed" because nothing in the code selects a non-compliant algorithm. That verdict means "not shown to violate", not "confirmed P-384, RSA-3072, ML-KEM or ML-DSA".

All 8 are reported as unreachable from the application. 5 of them are in `src-tauri/src/lib.rs`, `forwarder.rs` and `hyper_client.rs`, and 3 of those are in test code. I haven't checked how the other 3 are unreachable.

| Findings | Location | What it does |
|---|---|---|
| 1 | `lib.rs:603` | Installs the rustls `ring` default provider |
| 3 | `forwarder.rs:7746`, `9220`, `9329` | Install the same provider in tests |
| 2 | `hyper_client.rs:62-63` | `HttpsConnectorBuilder` with webpki roots (the connector builder is one finding on line 62, the roots call another on lines 62-63) |
| 1 | `hyper_client.rs:622` | Loads the native root certificates |
| 1 | `hyper_client.rs:625` | `rustls::ClientConfig::builder()` |

**Plan (nothing has been changed):**
1. Check which cipher suites and key-exchange groups the rustls `ring` provider offers. By default these are X25519, P-256 and P-384, plus ECDSA, RSA and Ed25519 signatures. X25519, P-256 and Ed25519 would be flagged.
2. Restrict the key-exchange groups to P-384, or to a hybrid group with ML-KEM once a provider supports it. This means building a custom `CryptoProvider`, for example with `aws-lc-rs`.
3. Restrict accepted signature schemes to P-384 ECDSA, RSA-3072 or larger, and ML-DSA when it becomes available.
4. Review the webpki and native root stores. Roots with RSA-2048 or P-256 keys fall outside the policy.
5. Add a test that opens a TLS connection and asserts the negotiated group and signature scheme.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/lib.rs", "lines": [603, 603], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [7746, 7746], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9220, 9220], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9329, 9329], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 62], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [622, 622], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"}
]}
```