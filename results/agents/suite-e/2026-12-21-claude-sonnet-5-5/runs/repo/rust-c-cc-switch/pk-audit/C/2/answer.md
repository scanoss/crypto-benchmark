**Summary:** The scanner found no direct use of a public-key algorithm in this project. It lists 56 findings, all in project code. The ones relevant to your question are 6 TLS setup calls and 2 certificate-store loads. The rest are SHA-256, HMAC-SHA256 and random-number generation, which are not public-key algorithms. I did not open the source files to check the scanner's results.

**Inventory**
- **Key exchange and signatures:** none are called directly. The project hands TLS to rustls with the `ring` provider, and the application code does not choose the key-exchange or signature algorithms.
- **Certificates:** two calls load trust roots, `with_webpki_roots` at `hyper_client.rs:62-63` and `load_native_certs` at `hyper_client.rs:622`. Neither fixes an algorithm.
- **TLS and protocol setup:** `install_default` for the `ring` provider at `lib.rs:603`, and at `forwarder.rs:7746`, `9220` and `9329` (all three in tests). `HttpsConnectorBuilder::new` is at `hyper_client.rs:62` and `ClientConfig::builder` is at `hyper_client.rs:625`.

**Flagging:** None of these calls pins P-384, RSA-3072, ML-KEM or ML-DSA, so I marked all eight "flagged". That means "not shown to be allowed", not "found to use a weak algorithm". The negotiated algorithms depend on the rustls and `ring` defaults, and I did not see those in the code. All eight are reported as "unknown" because of that. The scanner marks all eight as unreachable.

**Plan (nothing changed yet):**
1. Check the rustls and `ring` versions and the enabled cipher suites and key-exchange groups. This shows which public-key algorithms the connections can actually negotiate.
2. Decide whether to restrict the TLS provider to P-384 groups, or move to a provider with ML-KEM hybrid support, once one is available.
3. Replace the single `install_default` call in `lib.rs` with an explicit provider configuration, and make the test code use the same one.
4. Pin the trust store (webpki roots vs native certs) and check that those roots use RSA-3072 or P-384 keys.
5. Re-run the scan to confirm.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/lib.rs", "lines": [603, 603], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [7746, 7746], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9220, 9220], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9329, 9329], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 62], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [622, 622], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```