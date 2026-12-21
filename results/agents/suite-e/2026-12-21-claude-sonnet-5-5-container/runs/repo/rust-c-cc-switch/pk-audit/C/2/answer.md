## Audit result

The Rust code in this project calls no public-key primitive directly. I found no RSA, ECDSA, Ed25519, X25519, ECDH, DH or DSA call. I also found no key generation, signing, verification or key-agreement call, and no ML-KEM or ML-DSA.

All public-key use is indirect, through TLS (`rustls` with the `ring` provider). Those call sites don't choose a key-exchange or signature algorithm. The cipher suites and the certificate signature algorithms come from rustls and ring defaults, and from the servers the app connects to. I can't confirm from the source that these are P-384, RSA-3072, ML-KEM or ML-DSA. The default rustls groups normally include X25519 and P-256, which are not allowed. I marked these sites **flagged**, with the algorithm as "unknown". This is conservative, because the source doesn't fix an algorithm.

**Flagged (TLS and certificate sites, algorithm not fixed):**
- `src-tauri/src/lib.rs:603` installs the ring crypto provider for rustls.
- `src-tauri/src/proxy/hyper_client.rs:62-63` builds an HTTPS connector with the webpki root certificates.
- `src-tauri/src/proxy/hyper_client.rs:622` loads the native root certificates.
- `src-tauri/src/proxy/hyper_client.rs:625-627` builds a rustls `ClientConfig` with no client authentication.
- `src-tauri/src/proxy/forwarder.rs` lines 7746, 9220 and 9329 install the ring provider in tests.

**Allowed (no public-key algorithm):**
- SHA-256 hashes are used for fingerprints, PKCE challenges and sync checksums.
- HMAC-SHA256 is used in `s3.rs`, `coding_plan.rs` and `workbuddy_account/quota.rs`.
- These are symmetric or hash operations, so the allow-list doesn't apply to them. I left them out of the claims because you asked about key exchange, signatures and certificates. HMAC-SHA256 and SHA-256 aren't vulnerable to a quantum attack in the way public-key algorithms are.

I left out the TypeScript and `.mjs` findings, which are outside the Rust scope.

## Plan (no changes made)
1. Pin the rustls key-exchange groups explicitly. Use a provider that offers X25519MLKEM768 or another ML-KEM hybrid, and drop X25519 and P-256 where servers allow it. Do this once in `lib.rs:603`, and make the `hyper_client.rs` configs use that provider.
2. Check which signature algorithms the certificate verifier accepts. Server certificates come from public CAs, which mostly use RSA-2048 or P-256, so full compliance depends on the servers. Record that as an external limit.
3. Make the test provider installs in `forwarder.rs` call the same shared setup function, so the tests match production.
4. Add a test that asserts the negotiated group, to catch a regression.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/lib.rs", "lines": [603, 603], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 62], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [622, 622], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 627], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [7746, 7746], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9220, 9220], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9329, 9329], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```