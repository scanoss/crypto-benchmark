**Findings:** The Rust code has no direct use of a public-key algorithm. I found no RSA, ECDSA, Ed25519, X25519, ECDH or DH call, and no ML-KEM or ML-DSA call. The only public-key exposure is through TLS and certificate handling. In those calls rustls and webpki choose the algorithms, so the source doesn't fix them. I set those claims to "flagged" because they negotiate public-key algorithms I can't confirm are P-384, RSA-3072, ML-KEM or ML-DSA. The default rustls ring provider negotiates X25519, P-256 and P-384 key exchange. It also verifies RSA, ECDSA and Ed25519 signatures. The key exchange and signature algorithms are therefore "unknown" in the claims.

**Inventory** (the Rust files only; the scanner's `.mjs` and `.tsx` findings are out of scope):
- **TLS and key exchange:** `lib.rs:603` installs the rustls ring crypto provider. It is unreachable according to the scanner. `forwarder.rs` lines 7746, 9220 and 9329 do the same, all in tests. `hyper_client.rs` has `HttpsConnectorBuilder::new` (line 62), `ClientConfig::builder` (line 625) and two `TlsConnector.connect` calls (lines 431 and 537). All of these are unreachable according to the scanner.
- **Certificates:** `hyper_client.rs` loads the webpki root store (lines 62–63) and the native root certificates (lines 622–623). These are unreachable according to the scanner.
- **Signatures:** None are made or verified by project code. The "signing" in `s3.rs` and `coding_plan.rs` is HMAC-SHA-256 for request authentication, which is symmetric.
- **Hashes and MACs:** There are many SHA-256 and HMAC-SHA-256 uses. These aren't public-key algorithms, so I left them out of the claims. They are allowed under the policy, and SHA-256 and HMAC-SHA-256 are not quantum-vulnerable in the way public-key algorithms are.

**Plan** (nothing has been changed):
1. Confirm the negotiated TLS key exchange and signature algorithms. Check the rustls version and features, and which cipher suites and key-exchange groups are enabled.
2. Restrict the provider to P-384 key exchange where the servers allow it. Drop X25519 and P-256.
3. Add hybrid ML-KEM key exchange. Use rustls's post-quantum provider (for example `rustls-post-quantum`), or `aws-lc-rs` if it supports it.
4. Limit the accepted server certificate signatures to RSA-3072 or larger and P-384 ECDSA. Third-party public servers may only offer other algorithms, so test for breakage first. Allow an exception list if needed.
5. Tests: change the `forwarder.rs` provider installs to match the production provider.
6. Add a CI check that flags new direct uses of public-key algorithms.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/lib.rs", "lines": [603, 603], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [7746, 7746], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9220, 9220], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9329, 9329], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 62], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 432], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 538], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [622, 622], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [623, 623], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```