**The repository is not ready for post-quantum cryptography, but its exposure is small.** The only quantum-vulnerable public-key use is TLS. Rust code sets up the TLS client in two places, and no code in the repository generates, signs with, or parses public keys or certificates directly.

**Quantum-vulnerable uses (both TLS clients):**
- `src-tauri/src/utils/network.rs`, line 54. It builds a rustls `ClientConfig` with the `ring` provider and webpki roots. The static inventory marks it reachable, from `download_package` through `NetworkManager`. TLS key exchange (ECDHE or X25519) and the server certificate signatures (RSA or ECDSA) are broken by a quantum computer. That algorithm list is my inference from rustls's default behavior, not something the code shows. The `ring` provider offers no post-quantum key exchange, so this connection has no post-quantum protection.
- `src-tauri/src/feat/clash.rs`, line 143. It calls `connector.connect(server_name, stream)` on a `tokio_rustls::TlsConnector` that reuses the shared TLS config. It has the same exposure. The inventory marks it unreachable, so it may be dead code.

**Not affected:**
- **SHA-256:** `config/dns.rs:48` and `core/runtime_bundle.rs:121`.
- **AES-256-GCM:** `config/encrypt.rs:20` and `config/encrypt.rs:36`. This is symmetric encryption with 256-bit keys, which is adequate against quantum attack.
- **Random number generation:** `getrandom` in `encrypt.rs:23`, `owner_identity.rs:172`, `service.rs:109`, `dirs.rs:163` and `server.rs:348`.
- **JavaScript build scripts:** these only use SHA-256 and `randomUUID`. They are outside the Rust scope.

**To migrate:** move to a rustls provider that supports hybrid post-quantum key exchange (X25519MLKEM768). Certificate signatures depend on the servers you connect to.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"}
]}
```