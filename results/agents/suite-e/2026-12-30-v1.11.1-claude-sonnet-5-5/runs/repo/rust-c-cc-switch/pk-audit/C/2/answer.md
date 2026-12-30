I found no use in this repository that names a public-key algorithm. I flagged none, and I marked all 11 TLS and certificate uses "allowed" with a caveat (below).

**What the inventory shows.** All 67 findings are in the project's own code. 56 are hashing (SHA-256 and HMAC-SHA-256) and CSPRNG calls, which are not public-key operations. The other 11 are TLS and certificate uses through rustls, hyper-rustls, tokio-rustls and rustls-native-certs.
- **Key exchange:** no direct call. Key exchange only happens inside the TLS handshake.
- **Signatures:** no direct signing or verification call.
- **Certificates:** only root-store loading, with `with_webpki_roots` and `load_native_certs` plus `add_parsable_certificates`. None of these calls generates or parses a specific key type.
- **TLS:**
  - `rustls::crypto::ring::default_provider().install_default()` installs the ring provider in `lib.rs` and in tests in `forwarder.rs`.
  - `ClientConfig::builder`, `HttpsConnectorBuilder::new` and `TlsConnector::connect` are in `hyper_client.rs`.
  - All of them leave the key-exchange and signature algorithms to the rustls and ring defaults.

**Caveat on the verdicts.** Nothing in the source fixes an algorithm, so I could not check any of these calls against your P-384 / RSA-3072 / ML-KEM / ML-DSA list. I marked them "allowed" only because I saw no disallowed algorithm. The ring provider's defaults most likely include X25519 and ECDSA P-256, which are not on your list. I did not see that in a tool result. Treat these as unresolved rather than compliant. The scanner also marks all 11 as unreachable. Most are in `hyper_client.rs`, whose call chains are partial, and the rest are the provider install in `lib.rs` and in tests.

**Plan (nothing changed yet):**
1. Check the `Cargo.toml` rustls features and the ring provider's default cipher suites and key-exchange groups, to confirm what the handshake can negotiate.
2. Check whether `hyper_client.rs` is actually reached at runtime, since the scanner marks it unreachable.
3. If X25519 or P-256 turn out to be enabled, build a custom `CryptoProvider` that restricts key-exchange groups to P-384 (secp384r1) and, once a rustls provider supports them, ML-KEM hybrids. Install it in `lib.rs` and in the test setups.
4. Restrict the accepted signature algorithms to P-384 or RSA-3072 and above. Root-store contents are outside the code's control, so the server certificates still decide which signature types appear.
5. Add a test that handshakes with a restricted provider and fails on any other group.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/lib.rs", "lines": [603, 603], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [7746, 7746], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9220, 9220], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9329, 9329], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 62], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 432], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 538], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [622, 622], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [623, 623], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"}
]}
```