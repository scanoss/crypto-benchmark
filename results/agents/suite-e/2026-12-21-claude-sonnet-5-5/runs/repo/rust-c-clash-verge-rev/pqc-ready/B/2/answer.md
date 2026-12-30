I can't give a full "ready" verdict, because the scanner found no direct use of quantum-vulnerable public-key algorithms in the Rust source. It did find two TLS uses. A TLS handshake normally uses public-key cryptography (key exchange and certificate signatures) that a quantum computer breaks. The inventory doesn't show which algorithms these handshakes negotiate, so I'm reporting them as TLS protocol uses.

**TLS uses (public-key cryptography is negotiated inside):**
- `src-tauri/src/utils/network.rs:54` builds a rustls `ClientConfig` with the `ring` crypto provider. It is reachable from `download_package`. The handshake would use classical key exchange and certificate signature verification against webpki roots.
- `src-tauri/src/feat/clash.rs:143` calls `tokio_rustls` `TlsConnector.connect`. The scanner marks it unreachable. It is still a TLS session open in the source.

The scanner reported the `network.rs` line twice, once for the config builder and once for the provider. I report it as one use.

**Not broken by a quantum computer** (symmetric, hash and random-number uses):
- AES-256-GCM in `src-tauri/src/config/encrypt.rs`, lines 20 and 36.
- SHA-256 in `src-tauri/src/config/dns.rs:48` and `src-tauri/src/core/runtime_bundle.rs:121`.
- Random-number generation with `getrandom` in `encrypt.rs`, `owner_identity.rs`, `service.rs`, `dirs.rs` and `server.rs`.

I left out the `.mjs` build scripts because they aren't Rust.

**Readiness:** I found no direct RSA, ECDSA, ECDH or similar calls. The quantum exposure is the TLS client traffic. To migrate, use a rustls provider that offers hybrid post-quantum key exchange (X25519+ML-KEM). The `ring` provider in use doesn't offer it. Certificate signatures stay classical until the server certificates change.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```