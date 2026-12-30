The inventory shows no key-exchange, signature or certificate calls that name a public-key algorithm. I found no use of RSA, ECDSA, Ed25519, X25519, DH or DSA. A broad source search for certificate and key terms found nothing more. I also didn't read any source files directly, so the only TLS uses I know of are the three the inventory lists.

**What the project does with public-key crypto**
- **TLS client, `src-tauri/src/feat/clash.rs:143`:** `tokio_rustls::TlsConnector.connect` opens a TLS session. The code doesn't pick a key-exchange or signature algorithm. Those are negotiated at runtime.
- **TLS config, `src-tauri/src/utils/network.rs:54`:** a rustls `ClientConfig` is built with the `ring` crypto provider and webpki root certificates. The scanner reports two findings on this one line (the config builder and the provider). I merged them into a single claim. Which algorithms get negotiated depends on the provider defaults, not on anything in this code. The `ring` defaults typically include X25519 and P-256 key exchange and ECDSA, RSA and Ed25519 signatures, but I haven't confirmed that from the dependency.
- **Non-public-key crypto:** the other findings are SHA-256 hashing, AES-256-GCM, and random-number generation (including the nonce at `config/encrypt.rs:23`). None of these is a public-key algorithm, so none is flagged.

**Verdicts**
- The two TLS claims are marked "flagged". The algorithm is "unknown", so I can't show it is P-384, RSA-3072, ML-KEM or ML-DSA. With the `ring` provider they will most likely negotiate non-allowed algorithms such as X25519, with no post-quantum hybrid.
- Nothing is marked "allowed", because I found no public-key use that is clearly P-384, RSA-3072, ML-KEM or ML-DSA.

**Plan (nothing changed yet)**
1. Confirm the negotiated cipher suites and key-exchange groups. Check the `rustls` and `ring` versions in `Cargo.toml`, and test a real handshake.
2. Replace the `ring` provider at `network.rs:54` with a provider that supports ML-KEM hybrid key exchange, such as `aws-lc-rs`. Restrict the key-exchange groups, and the signature algorithms the client accepts, to the allowed set.
3. Apply the same restricted configuration to the connector in `clash.rs`. It is built from the shared config at line 18.
4. Check what the remote servers support. Servers that can't do P-384, RSA-3072 or ML-KEM would need a documented exception.
5. Add a test that checks the negotiated groups, then re-run the inventory.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```