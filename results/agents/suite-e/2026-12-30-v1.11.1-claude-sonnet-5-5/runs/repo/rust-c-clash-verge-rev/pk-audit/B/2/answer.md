I found no key exchange, signature or certificate code that names its algorithm. The only public-key use is TLS through rustls, in two places, and I flagged both. The inventory has 19 findings, all in the project's own code. I didn't open the source files, so this rests on the scanner's output.

**TLS uses (public-key algorithms chosen by the library)**
- `src-tauri/src/utils/network.rs:54` builds a rustls `ClientConfig` with the `ring` default provider. Its root store is webpki. Neither the key-exchange group nor the signature or certificate algorithms are set in the code. The ring default provider offers X25519 and P-256/P-384 ECDHE, plus ECDSA, RSA and Ed25519 for certificate signatures. It has no ML-KEM or ML-DSA. I flagged it.
- `src-tauri/src/feat/clash.rs:143` calls tokio-rustls `TlsConnector.connect`. It is a TLS handshake whose algorithms come from the connector's config, and the code doesn't fix them. A classical key exchange is possible, so I flagged it.

**Findings I left out because they aren't public-key**
- AES-256-GCM in `config/encrypt.rs`
- SHA-256 hashing in several files
- CSPRNG calls (`getrandom`, `randomUUID`)
- The JavaScript `.mjs` scripts, which are outside the Rust scope

**Plan (nothing changed yet)**
1. Confirm in `network.rs` and `clash.rs` which `ClientConfig` each handshake uses. Also check which server certificates they validate, such as GitHub downloads or the delay test against proxies.
2. In `network.rs`, replace the `ring` provider with one that offers hybrid X25519MLKEM768, or a P-384-only group, and pin the signature algorithms. Check first that the rustls version supports this.
3. Restrict the allowed groups to ML-KEM or P-384. Remember that servers that don't support them will fail to connect, so decide whether to fall back.
4. Treat certificate signatures separately. Public web PKI certificates are mostly RSA-2048 or ECDSA P-256, and ML-DSA certificates aren't available yet. Record this as an accepted exception until they are.
5. Add tests that check the negotiated group and fail on a classical-only handshake.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```