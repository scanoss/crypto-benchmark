The Rust code has no key exchange or signature code. Its public-key surface is TLS and certificate handling through rustls. The inventory has 56 findings. I did not open the source files, so everything below comes from the inventory's findings.

**What the inventory shows**
- **Key exchange and signatures:** none. There are no ECDH, X25519, RSA, ECDSA, Ed25519 or ML-KEM/ML-DSA calls in the project's code.
- **Certificates and TLS:** these are all in `src-tauri/src/proxy/hyper_client.rs`:
  - Line 62 builds an HTTPS connector (`HttpsConnectorBuilder::new`).
  - Lines 62–63 load the bundled webpki root certificates.
  - Line 622 loads the operating system's root certificates.
  - Line 625 builds a rustls `ClientConfig`.

  None of these calls fixes a public-key algorithm. The algorithms come from the TLS handshake and the server certificates, so I can't confirm any of them is P-384, RSA-3072, ML-KEM or ML-DSA. Typical web certificates use RSA-2048 or P-256, and the TLS key exchange is usually X25519 or P-256. I marked all four as "flagged" because they can't be shown to be allowed. This is a judgement, and a runtime check would settle it.
- **Rustls provider installs:** the `rustls::crypto::ring::default_provider().install_default()` calls in `lib.rs` (line 603) and in three tests in `forwarder.rs` (lines 7746, 9220 and 9329) only select the crypto backend. They don't perform a handshake, so I didn't claim them.
- **Not public-key, so not claimed:**
  - SHA-256 hashing, used for PKCE challenges, fingerprints and sync checksums.
  - HMAC-SHA256, used for S3 and Volcengine request signing and the WorkBuddy proof MAC.
  - `randomUUID` in the TypeScript files, which is out of scope.

  None of these is quantum-vulnerable public-key crypto.

**Plan (nothing changed yet)**
1. Confirm which TLS key-exchange groups and signature algorithms the rustls `ClientConfig` negotiates. Check which `ring` provider and rustls version are in use.
2. Restrict or prefer allowed groups. rustls with `aws-lc-rs` offers X25519MLKEM768 and secp384r1 groups. If a provider swap is acceptable, move from `ring` to `aws-lc-rs`.
3. Review the webpki and native root stores. Server certificate algorithms are outside the project's control, so document this as an external dependency.
4. Add a test that asserts the negotiated algorithms.
5. Leave SHA-256 and HMAC-SHA256 as they are. They are acceptable against quantum attacks.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 62], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [622, 622], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```