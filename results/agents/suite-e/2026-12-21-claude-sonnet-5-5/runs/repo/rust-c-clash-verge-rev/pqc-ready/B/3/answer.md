The scanner found no direct use of quantum-vulnerable public-key algorithms (RSA, ECDSA, ECDH, DH and the like) in the project's Rust code. It did find two TLS uses in Rust. A TLS handshake does key exchange and certificate verification, and a quantum computer breaks both. I report these two as the quantum-vulnerable uses.

**TLS uses**
- `src-tauri/src/utils/network.rs`, line 54, is reachable. It builds a `rustls` client config with the `ring` provider and webpki root certificates. The key exchange and server signature checks are fixed by the TLS handshake, not by this call. They are probably classical ECDHE/X25519 and RSA/ECDSA certificates. A post-quantum hybrid key exchange would have to be enabled in the provider. The scanner lists two findings here (the config builder and the provider), but they are one call, so I report it once.
- `src-tauri/src/feat/clash.rs`, line 143, calls `connector.connect(...)` through `tokio-rustls`. The scanner marks it unreachable, but it is still a TLS session setup.

**Not affected**
- AES-256-GCM in `src-tauri/src/config/encrypt.rs` (lines 20 and 36). It is symmetric, so it is not broken by a quantum computer.
- SHA-256 in `dns.rs` and `runtime_bundle.rs`. It is a hash.
- Random-number generation with `getrandom`.
- The `.mjs` script findings are JavaScript, so they are out of scope.

**Readiness:** no application-level RSA, ECC or DH code needs replacing. The only exposure is TLS, which depends on `rustls` and `ring`. To migrate, I would enable a hybrid post-quantum key exchange there, such as X25519MLKEM768. The scanner did not report the cipher suites or key-exchange groups, so I can't say whether that is already on.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```