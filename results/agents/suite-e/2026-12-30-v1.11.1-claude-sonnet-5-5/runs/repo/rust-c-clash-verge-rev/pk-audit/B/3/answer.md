**Findings.** The scanner found 19 uses in the project's own code. Only three are public-key related, and they are all TLS client setup. I found no direct use of RSA, ECDSA, Ed25519, X25519, ML-KEM or ML-DSA, and no certificate or key parsing.

- `src-tauri/src/feat/clash.rs:143` calls `tokio_rustls::TlsConnector.connect`. It opens a TLS session, and the code doesn't choose the key exchange or signature algorithm.
- `src-tauri/src/utils/network.rs:54` builds a rustls `ClientConfig` with the `ring` default provider and webpki root certificates. This one line produced two scanner findings, and I report it as one claim. The `ring` provider's default key-exchange groups include X25519 and P-256, and its signature verification covers RSA, ECDSA and Ed25519. None of those is P-384, RSA-3072, ML-KEM or ML-DSA, and the code doesn't restrict them. There is no post-quantum key exchange.
- I flagged both TLS uses because the negotiated algorithms aren't pinned to the allowed set.
- The other 16 findings are AES-256-GCM, SHA-256, CSPRNG and nonce generation. They aren't public-key algorithms, so I left them out of the claims.

**Plan.** I haven't changed any files.
1. In `network.rs`, replace the default `ring` provider with a custom `CryptoProvider`. Restrict its key-exchange groups to secp384r1 and, if the provider supports it, a hybrid or ML-KEM group. Restrict its signature schemes to ECDSA P-384 and RSA of 3072 bits or more.
2. Check that the download servers support those groups. Keep a fallback until they do.
3. For `clash.rs:143`, apply the same restricted config to the `TlsConnector`. Its peers are probably arbitrary proxy servers, so check compatibility first.
4. Add tests that assert the negotiated group and signature scheme.
5. Re-run the inventory to confirm nothing outside the allowed set remains.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```