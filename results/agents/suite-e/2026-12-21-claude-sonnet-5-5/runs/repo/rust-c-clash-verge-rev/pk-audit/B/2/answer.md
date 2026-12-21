**Plan (nothing has been changed).** The inventory has 18 findings, and none of them is a key exchange, signature or certificate call. The only public-key-relevant findings are three TLS uses. The other findings are AES-256-GCM, SHA-256 and random-number generation, which aren't public-key algorithms.

| Finding | Location | Reachability | Verdict |
|---|---|---|---|
| `connector.connect` (tokio-rustls) | `src-tauri/src/feat/clash.rs:143` | unreachable | flagged |
| `rustls::ClientConfig::builder_with_provider` | `src-tauri/src/utils/network.rs:54` | reachable | flagged |
| `rustls::crypto::ring::default_provider` | `src-tauri/src/utils/network.rs:54` | reachable | flagged |

I flagged all three because the calls don't fix a key-exchange or signature algorithm. The scanner reports the algorithm as "none". They can't be confirmed as P-384, RSA-3072, ML-KEM or ML-DSA, so they count as not allowed. I assumed the ring provider's default suites include classical groups such as X25519 and P-256, but the tools did not show me this. Treat that as unverified.

Steps for the migration:
1. In `network.rs:54`, replace the default ring provider with a provider that has an explicit list of cipher suites. That list should allow only the P-384 curve (secp384r1) for key exchange and ECDSA, or RSA with at least 3072 bits. It should also add a hybrid or ML-KEM key exchange once the rustls version supports it.
2. Check the `clash.rs:143` connector's config. It is currently unreachable, so it has lower priority, but give it the same provider.
3. Check which root certificates the webpki-rooted config trusts, since the server's own signatures and certificates are outside our control.
4. Add a test that checks the negotiated group and signature algorithm.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```