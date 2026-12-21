I found no public-key algorithm in this project that I could confirm. The inventory has 18 findings, all in the project's own code. Fifteen are symmetric or hash primitives: AES-256-GCM, SHA-256 and CSPRNG. Three are TLS usages. There are no signature, certificate or standalone key-exchange findings, and no RSA, ECDSA, Ed25519, X25519 or DH calls.

**TLS usages (the only public-key exposure)**
- `src-tauri/src/utils/network.rs:54` builds a rustls `ClientConfig` with the ring default provider. It is reachable from `download_package`. The inventory also lists the provider call as a second finding on the same line, so I report it once. The code doesn't pin a key-exchange group or signature scheme, so the algorithm is "unknown". I flagged it because it isn't pinned to P-384, RSA-3072, ML-KEM or ML-DSA. The negotiated algorithms come from the provider's defaults and the server, and I haven't seen them through a tool.
- `src-tauri/src/feat/clash.rs:143` calls `tokio_rustls` `TlsConnector.connect`. It is unreachable, but it is still a TLS session with no pinned algorithm, so I flagged it too.

**Plan (nothing changed yet)**
1. Confirm which key-exchange groups and signature schemes the ring provider offers by default. I haven't verified this.
2. Build a custom rustls `CryptoProvider` that offers only P-384 (secp384r1) and, once the provider supports it, ML-KEM hybrids. Apply it in `build_webpki_rooted_tls_config`.
3. Apply the same configuration to the `clash.rs` connector, or remove that dead path.
4. Check the server certificates for RSA-3072 or P-384 chains. The webpki roots are outside this project's control, so decide whether to accept the exception.
5. Add a test that asserts the negotiated group.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```