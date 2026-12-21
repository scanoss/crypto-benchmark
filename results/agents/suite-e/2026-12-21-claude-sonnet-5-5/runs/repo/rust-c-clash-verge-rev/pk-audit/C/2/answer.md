## Audit result

The Rust source has no direct use of key exchange, signatures or certificates. The only public-key activity is two TLS client setups through rustls. Neither one names a public-key algorithm. The ring provider and the server decide which key-exchange and signature algorithms get used.

**TLS uses**
- `src-tauri/src/utils/network.rs:54` builds a rustls `ClientConfig`. It uses the `ring` default provider, the safe default protocol versions, the webpki root certificates and no client auth. This one is reachable. Certificate validation, key exchange and signature algorithms all come from the provider defaults. Those defaults include X25519, secp256r1, ECDSA P-256 and RSA, and they include no ML-KEM or ML-DSA. I marked it **flagged**, because the call does not pin P-384, RSA-3072, ML-KEM or ML-DSA.
- `src-tauri/src/feat/clash.rs:143` calls `TlsConnector::connect`, a TLS handshake that uses the shared `TLS_CONFIG`. The scanner marks this one unreachable. The algorithm is not fixed here either, so I marked it **flagged**.

I did not inspect where `TLS_CONFIG` is built.

**Other cryptography, not public-key**
These are all outside the flagged set, so I did not list them as claims.
- SHA-256 in `config/dns.rs:48` and `core/runtime_bundle.rs:121`.
- AES-256-GCM in `config/encrypt.rs:20` and `:36`.
- Random-number generation with `getrandom` in several files.
- The scanner also found SHA-256 and `randomUUID` in `.mjs` scripts. They are in another language, so they are out of scope.

**Plan (nothing has been changed)**
1. Find where `TLS_CONFIG` is built, and make both TLS paths use one rustls configuration.
2. Choose a crypto provider that supports hybrid or ML-KEM key exchange. Restrict the key-exchange groups and signature schemes to the allowed set. Public web servers will probably not support that set, so decide whether to allow a fallback.
3. Expect that the webpki roots and public servers use RSA-2048 or P-256 certificates. That is a compatibility limit you can't fix on the client side. Record it as an accepted exception until servers migrate.
4. Add a test that checks the negotiated groups.

```json
{"claims": [{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 57], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}, {"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}]}
```