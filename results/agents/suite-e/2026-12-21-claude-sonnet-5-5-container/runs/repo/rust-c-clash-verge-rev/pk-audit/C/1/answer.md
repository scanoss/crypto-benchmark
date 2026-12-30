**Findings**

The project's Rust code has no direct key exchange, signature or certificate calls. The only public-key-related uses are three TLS client setups that go through rustls. None of them names a public-key algorithm in code. The scanner lists only these three, so I did not search for others.

- `src-tauri/src/utils/network.rs:54` builds a rustls `ClientConfig` with the ring provider, webpki roots and the safe default protocol versions. The key exchange, signature and certificate algorithms are negotiated at runtime from the provider defaults and are not fixed in code. The provider defaults include classical key exchange (X25519, P-256, P-384) and classical signatures (ECDSA, RSA, Ed25519). I flag this as unknown and classical.
- `src-tauri/src/feat/clash.rs:143` is a `TlsConnector.connect` handshake. The scanner marks it unreachable. Its algorithms are also negotiated at runtime, so I flag it the same way.
- `network.rs:54` is reported twice by the scanner, once for `ClientConfig.builder_with_provider` and once for `ring::default_provider`. It is one call, so I made one claim.

None of the three is P-384, RSA-3072, ML-KEM or ML-DSA by construction. I flagged all three.

The other Rust uses are not public-key algorithms, so I marked them allowed and did not flag them:
- SHA-256 in `dns.rs:48` and `runtime_bundle.rs:121`.
- AES-256-GCM in `encrypt.rs:20` and `encrypt.rs:36`.

I left out the random-number calls (`getrandom`). They are not public-key operations. I also left out the `.mjs` scripts, which are not Rust.

**Plan (nothing changed yet)**
1. Pin the rustls provider's key-exchange groups and signature algorithms in `network.rs`. Move to a provider with ML-KEM hybrid groups, such as rustls with aws-lc-rs and X25519MLKEM768. Restrict the groups to P-384 and ML-KEM.
2. Reuse the same restricted configuration for `TLS_CONFIG` in `clash.rs`.
3. Check which server certificates the webpki roots will accept. Public CAs mostly issue RSA-2048 or P-256 certificates. Authentication therefore can't be fully PQ-safe until the servers and CAs support ML-DSA.
4. Add a test that checks the negotiated groups.
5. Leave SHA-256 and AES-256-GCM as they are, since both are acceptable.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 57], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/config/dns.rs", "lines": [48, 48], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/core/runtime_bundle.rs", "lines": [121, 121], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/config/encrypt.rs", "lines": [20, 20], "algorithm": "AES-256-GCM", "what": "other", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/config/encrypt.rs", "lines": [36, 36], "algorithm": "AES-256-GCM", "what": "other", "verdict": "allowed"}
]}
```