I've finished checking the inventory and the TLS config code. Here is the audit and the plan. I changed nothing.

**What the project uses**
- **Key exchange, signatures, certificates:** the project's own code has no direct calls for any of these. The inventory has 19 findings. The only public-key-related ones are two TLS uses. The rest are SHA-256, AES-256-GCM and random number generation, which aren't public-key algorithms.
- **`src-tauri/src/utils/network.rs`, line 54:** this builds a rustls client config with the `ring` crypto provider and the webpki root certificates. The call doesn't pin any key-exchange or signature algorithm. The handshake would negotiate them from the provider's defaults. I didn't open that provider's source, but I expect those defaults to include X25519, ECDSA P-256/P-384 and RSA. Those are not ML-KEM or ML-DSA, and they are partly outside your allowed list.
- **`src-tauri/src/feat/clash.rs`, line 143:** this is a `tokio_rustls` `TlsConnector.connect` call, a TLS handshake. It also doesn't fix an algorithm. I didn't read the lines around it, so I don't know which TLS config it uses.

**Flags**
- I marked both TLS uses "flagged". I can't confirm they stay within P-384, RSA-3072, ML-KEM or ML-DSA, and a classical key exchange is likely. If you'd rather count "can't tell" as allowed, change those two verdicts.
- Nothing else is flagged. No direct RSA, ECDSA, Ed25519, X25519 or DH calls were found.

**Plan (not started)**
1. Read the two TLS call sites to confirm which config the `clash.rs` connector uses.
2. Check the rustls and `ring` versions and the cipher suites and key-exchange groups the provider enables.
3. Decide on a replacement. One option is a rustls provider that offers hybrid or ML-KEM key exchange, such as `aws-lc-rs`, and restricts groups and signature schemes to your allowed list. Public webpki roots are mostly RSA and ECDSA, so server authentication can't be fully post-quantum yet.
4. Make the change in `build_webpki_rooted_tls_config`, then run the network and upgrade tests.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```