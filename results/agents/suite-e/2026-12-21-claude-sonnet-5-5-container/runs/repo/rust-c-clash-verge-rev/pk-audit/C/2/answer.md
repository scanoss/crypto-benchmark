I found no standalone key-exchange, signature or certificate code in the project's Rust source. The only public-key cryptography comes from two TLS client uses. In both, the library picks the key-exchange and signature algorithms, not the project's code, so I can't pin an algorithm to either call. I treated each as flagged because the algorithm is unknown.

**Inventory**

- **`src-tauri/src/utils/network.rs:54-57`** builds a rustls `ClientConfig` with the ring crypto provider, default protocol versions and the webpki root certificates.
  - The TLS handshake and certificate verification therefore use rustls's default suites, which are typically X25519 or P-256 key exchange with ECDSA, RSA or Ed25519 signatures.
  - Nothing in the code fixes P-384, RSA-3072, ML-KEM or ML-DSA, so I marked it **flagged** with algorithm "unknown".
- **`src-tauri/src/feat/clash.rs:143`** runs a TLS handshake with `TlsConnector::connect`, using the shared `TLS_CONFIG`. The scanner marks this call unreachable.
  - It has the same unknown algorithm, so I marked it **flagged**.

The other Rust findings aren't public-key algorithms, so I left them out of the claims:
- SHA-256 hashing in `config/dns.rs:48` and `core/runtime_bundle.rs:121`.
- AES-256-GCM in `config/encrypt.rs:20` and `:36`.
- Random-number generation in several files.

I skipped the `.mjs` findings as out of scope, since they aren't Rust.

**Plan (no files changed)**

1. Confirm which cipher suites and key-exchange groups the rustls and ring defaults negotiate. Also confirm which signature algorithms the webpki roots use.
2. Switch the provider to one that offers ML-KEM hybrid key exchange, such as rustls with aws-lc-rs and its post-quantum groups. Restrict the groups to P-384 or ML-KEM and the signature schemes to P-384, RSA-3072 or ML-DSA where the servers allow it.
3. Apply the same configuration to the `TLS_CONFIG` used in `clash.rs`.
4. Add a test that checks the negotiated group and signature scheme.
5. Re-run the inventory.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 57], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```