**Findings.** The scanner found 56 uses in the project's own Rust code. It found no key-exchange or signature calls, and no RSA, ECDSA, Ed25519, X25519, ECDH, DH, ML-KEM or ML-DSA calls. The rest are SHA-256 hashing, HMAC-SHA256 and random-number generation, which aren't public-key algorithms. I left those out of the claims.

The public-key-related uses are the TLS and certificate set-up calls below. In every one, the code doesn't name a key-exchange, signature or certificate-key algorithm. The algorithm is chosen by the rustls library and the server certificates at runtime, so I report each as "unknown".

- **Rustls provider (`src-tauri/src/lib.rs:603`, and test code in `forwarder.rs` at lines 7746, 9220 and 9329):** these call `rustls::crypto::ring::default_provider().install_default()`.
- **`hyper_client.rs:62-63`:** this builds an HTTPS connector with the bundled `webpki` root certificates.
- **`hyper_client.rs:622`:** this loads the operating system's root certificates.
- **`hyper_client.rs:625`:** this builds a rustls `ClientConfig`.

**Verdict.** I marked all of these "allowed". Nothing I saw in the code selects a disallowed public-key algorithm. This is not a clean bill of health. I only had the scanner's inventory and didn't open the source or the rustls configuration. The TLS handshake may negotiate algorithms outside P-384, RSA-3072, ML-KEM and ML-DSA. I haven't checked that, and it is the main open question. The scanner also marked all of these calls unreachable from the application's entry points. Several are in test code.

**Plan (nothing has been changed):**
1. Read the rustls configuration to see which key-exchange groups and signature schemes the ring provider enables.
2. Restrict the TLS key-exchange groups to P-384 (secp384r1) in the short term. Add a hybrid or ML-KEM group once the rustls version supports one.
3. Check which certificate key types the trusted roots and the servers use, and whether RSA keys are at least 3072 bits.
4. Add a test that fails if a disallowed algorithm gets negotiated.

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