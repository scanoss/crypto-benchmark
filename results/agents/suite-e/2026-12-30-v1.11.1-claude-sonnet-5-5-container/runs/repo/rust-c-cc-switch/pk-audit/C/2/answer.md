I found no public-key algorithm named anywhere in the project's Rust code. There are no direct calls for RSA, ECDSA, Ed25519, X25519, ECDH, ML-KEM or ML-DSA. The scanner's 67 findings are mostly SHA-256, HMAC-SHA-256 and random-number generation. A targeted grep for those algorithm names found only strings and comments, such as an `id_ed25519` path in a test and `ssh` command prefixes. I did not open the files themselves, so this rests on the scanner output and the grep.

The only key-exchange, signature and certificate activity is TLS through rustls, tokio-rustls and hyper-rustls:

- **Provider:** `rustls::crypto::ring::default_provider().install_default()` is called at `lib.rs:603` and in three tests in `forwarder.rs`. It sets the provider but does not choose an algorithm.
- **Connections:** `hyper_client.rs` opens TLS in `HttpsConnectorBuilder` (lines 62–63) and in `TlsConnector.connect` (lines 431–432 and 537–538). It also builds a `ClientConfig` at line 625.
- **Trust roots:** `hyper_client.rs` loads webpki roots at lines 62–63 and native roots at lines 622–623.
- **Reachability:** the scanner marks all of these as unreachable.

The negotiated key exchange, signature and certificate algorithms come from rustls and ring defaults, not from this code. I therefore could not confirm that any of these uses is P-384, RSA-3072, ML-KEM or ML-DSA. I marked them "flagged" and used "unknown" for the algorithm, which means "cannot be shown allowed". It does not mean I saw a disallowed algorithm. I did not check the Cargo configuration, so I can't say whether the ring defaults include X25519, P-256 or RSA of unconfirmed size, or whether a post-quantum group is enabled.

The scanner's other 55 findings are hashes, MACs and random-number generation, which are out of scope for this public-key check. The SHA-256 uses and the HMAC use in `coding_plan.rs` (`volcengine_sign`) are symmetric or hash-based, so I did not claim them.

**Plan (nothing changed yet):**
1. Check `Cargo.toml` for the rustls and ring features in use, and for any custom `ClientConfig` that restricts cipher suites or key-exchange groups.
2. Decide the TLS policy. Either switch to a provider that offers ML-KEM hybrid groups, or pin the key-exchange groups and signature algorithms to the allowed set.
3. Apply that policy in one place, in `lib.rs:603` and `hyper_client.rs:625`. Update the three test installs in `forwarder.rs` to match.
4. Confirm the TLS code is actually used, since the scanner marked it unreachable.
5. Add a test that asserts the negotiated groups.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/lib.rs", "lines": [603, 603], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 432], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 538], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [622, 623], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```