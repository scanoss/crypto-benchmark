**No, I can't call this repository post-quantum ready. It has no explicit public-key calls, but its TLS use depends on quantum-vulnerable cryptography.** The inventory covers the whole Rust project and flags 67 uses.

**Explicit public-key use.** I found no RSA, ECDSA, Ed25519, ECDH, X25519, DH or DSA calls in the project's own code. None of the uses is a post-quantum algorithm either.

**Implicit public-key use through TLS.** The only exposure is TLS through `rustls`, `tokio-rustls` and `hyper-rustls`. These calls don't name an algorithm, so I list them as "unknown". A normal TLS handshake uses elliptic-curve key exchange and certificate signatures, and a quantum computer breaks both. Which exact algorithms are used depends on the `rustls` provider and the server. The inventory marks all three calls as unreachable from an entry point, so treat them as latent exposure rather than confirmed live paths.
- `src-tauri/src/proxy/hyper_client.rs` lines 431-432 and 537-538: `TlsConnector.connect` opens a TLS session.
- `src-tauri/src/proxy/hyper_client.rs` line 625: `rustls::ClientConfig::builder()` creates the TLS client context.

I left out several related lines because they only set up TLS and are not themselves TLS operations or key use:
- `hyper_client.rs` lines 62-63 and 622-623 build a connector with web PKI roots and load root certificates.
- `lib.rs` line 603 and three test lines in `forwarder.rs` (7746, 9220, 9329) install the `rustls` crypto provider.

**Not affected by a quantum computer** (symmetric or hash only):
- **SHA-256:** used in about 30 places for fingerprints, PKCE challenges, S3 and Volcengine request signing, and revision hashes.
- **HMAC-SHA-256:** used in `services/s3.rs`, `services/coding_plan.rs` and `workbuddy_account/quota.rs`.
- **`crypto.randomUUID`:** used in the TypeScript files, which are out of scope anyway.

**For migration:** the TLS client configuration in `hyper_client.rs` is the single place to look. Check whether the `rustls` provider can offer hybrid post-quantum key exchange such as X25519+ML-KEM. Certificate signatures from the servers you connect to are outside this code.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 432], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 538], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```