**Findings.** The scanner found 56 uses. None of them is an explicit key exchange, signature or certificate-parsing call. The inventory has no ECDH, ECDSA, RSA, Ed25519, ML-KEM or ML-DSA call. The rest are SHA-256 hashes, HMAC-SHA256 and random-number generation. I didn't read the source files directly. These findings come from the scanner's inventory only. All 8 uses that touch public-key material are TLS or certificate setup through rustls, and the algorithms they use are chosen elsewhere:

- **Provider install:** `rustls::crypto::ring::default_provider().install_default()` appears in `lib.rs:603` and in three test sites in `forwarder.rs`.
- **TLS client setup:** `HttpsConnectorBuilder::new()` with `.with_webpki_roots()`, and `rustls::ClientConfig::builder()`, both in `hyper_client.rs`.
- **Root certificates:** `load_native_certs()` in `hyper_client.rs`.

The scanner marks all 8 as unreachable from the application's entry points.

**Verdicts.**
- I set each of these 8 to "flagged" with algorithm "unknown". The call doesn't fix an algorithm. The ring provider's defaults aren't P-384, RSA-3072, ML-KEM or ML-DSA, so I can't show them to be allowed. The ring provider's default key-exchange groups include X25519 and P-256, but that comes from my own knowledge of the library, not from anything the tools showed.
- The hash, HMAC and random-number findings aren't public-key algorithms, so I made no claims for them.

**Plan (nothing changed yet).**
1. Read the rustls `ClientConfig` setup in `hyper_client.rs` to see which key-exchange groups and signature schemes are enabled.
2. Switch the crypto provider to one that supports ML-KEM hybrid key exchange, such as aws-lc-rs, and restrict the groups to P-384 and ML-KEM.
3. Check which root certificates and signature types (ECDSA P-256, RSA-2048) the trust store accepts, and decide whether to restrict them.
4. Update the test provider installs in `forwarder.rs` to match, and re-run the tests.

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