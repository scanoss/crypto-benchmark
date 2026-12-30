I found no direct use of key exchange, signatures or certificate code in the project's own Rust source. The only public-key-relevant uses are TLS client setups that go through rustls. I did not change any file.

**Inventory**
- `src-tauri/src/utils/network.rs:54` builds a rustls `ClientConfig` with the `ring` default provider and the webpki root certificates. The scanner reports it as reachable, through `download_package` and `NetworkManager`. The `ring` provider supports X25519 and P-256 key exchange and ECDSA/RSA signature verification. The call fixes none of them, so the algorithm is "unknown". I flagged it because the default provider's suites include algorithms outside your allowed set (X25519, P-256). Nothing restricts it to P-384, RSA-3072, ML-KEM or ML-DSA.
- `src-tauri/src/feat/clash.rs:143` opens a TLS connection with `TlsConnector.connect`. The scanner reports it as unreachable. It uses the same config as the entry above, so the algorithm is again "unknown". I flagged it for the same reason.
- The other findings are SHA-256 hashing, AES-256-GCM and CSPRNG calls. They aren't public-key algorithms, so I left them out of the claims.
- `use_rustls_tls()` calls in `backup.rs:107` and `media_unlock_checker/mod.rs:17` are reqwest configuration, not separate crypto calls.

**Plan (nothing executed)**
1. Build a custom rustls `CryptoProvider` that limits key exchange to P-384 (`secp384r1`) and, where available, hybrid ML-KEM groups. Drop X25519 and P-256.
2. Limit the signature-verification schemes to ECDSA P-384 and RSA with keys of 3072 bits or more.
3. Check whether public servers the app contacts, such as subscription and download hosts, still negotiate with that restricted set. If they don't, record an exception.
4. Add a test that asserts the negotiated group and signature scheme.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```