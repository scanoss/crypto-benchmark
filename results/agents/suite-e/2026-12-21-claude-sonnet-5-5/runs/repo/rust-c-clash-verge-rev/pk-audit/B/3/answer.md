**Inventory.** The scanner found 18 findings, all in the project's own code. Only the TLS ones involve public-key crypto. The rest are SHA-256, AES-256-GCM and CSPRNG calls. Those are not public-key algorithms, so I left them out of the claims.

- **`src-tauri/src/utils/network.rs:54`** builds a rustls `ClientConfig` with the `ring` default provider. It is reachable from `download_package`. The scanner lists two findings for this line, but it is one call, so I report it once. The code does not fix the key-exchange, signature or certificate algorithms. They come from the provider defaults and the webpki roots. I did not see the cipher-suite or group list, so the algorithm is "unknown". I flagged it because nothing in the code limits negotiation to P-384, RSA-3072, ML-KEM or ML-DSA. The ring provider's defaults normally include X25519 and P-256.
- **`src-tauri/src/feat/clash.rs:143`** is a `tokio_rustls` `TlsConnector.connect` call. It is unreachable, and the algorithm is also unfixed. I flagged it for the same reason.

**Plan (nothing changed yet):**
1. Confirm the negotiated key-exchange groups and signature schemes in `network.rs` and `clash.rs`. Check the rustls provider settings and any custom verifier.
2. Replace the default `ring` provider with one that restricts key exchange to ML-KEM, or hybrid ML-KEM with P-384. Limit signatures to P-384, RSA-3072 or ML-DSA.
3. Check whether the unreachable code in `clash.rs` is dead. If so, remove it. If not, apply the same restrictions there.
4. Add tests that assert the negotiated groups. Keep the project's existing hashes and AES-256-GCM as they are.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```