**Short answer:** I found no direct use of public-key cryptography in the project's Rust code. The only exposure is indirect, through TLS.

The scan has 56 findings. All are in the project's own code. They break down as follows:
- **Hashing and MAC:** SHA-256 (25 findings) and HMAC-SHA256 (6). Grover's algorithm only halves their effective strength, so a quantum computer does not break them.
- **Random numbers:** 17 CSPRNG findings. These are not public-key cryptography.
- **No signatures or key exchange:** There are no RSA, ECDSA, Ed25519, ECDH, X25519 or DH calls, and no direct key generation. No finding has a PQC status of "none".

**TLS exposure (indirect):**
- `src-tauri/src/proxy/hyper_client.rs`, lines 62–63: a TLS connector built with `hyper-rustls` and the webpki root certificates.
- `src-tauri/src/proxy/hyper_client.rs`, line 625: `rustls::ClientConfig::builder()`.
- A TLS handshake uses a classical key exchange (typically X25519 or ECDHE) and certificate signatures (RSA or ECDSA). A quantum computer breaks all of these.
- The code does not choose these algorithms. They come from the rustls and ring defaults, so I report the algorithm as "unknown".
- The scanner marks both calls unreachable from the application's entry points, so the exposure may be small or absent in practice.

**Not reported as uses:**
- `rustls::crypto::ring::default_provider().install_default()` appears in `lib.rs` (line 603) and `forwarder.rs` (lines 7746, 9220, 9329). It only selects the crypto provider. The `forwarder.rs` hits are in tests.
- Loading native root certificates (`hyper_client.rs`, line 622) reads certificates but does not perform an operation on them.

**Readiness:** The repository has no hard-coded quantum-vulnerable public-key primitives. Its post-quantum readiness depends on the rustls and ring versions and configuration. Moving to hybrid key exchange (such as X25519MLKEM768) would be a dependency or provider change, not a code rewrite.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```