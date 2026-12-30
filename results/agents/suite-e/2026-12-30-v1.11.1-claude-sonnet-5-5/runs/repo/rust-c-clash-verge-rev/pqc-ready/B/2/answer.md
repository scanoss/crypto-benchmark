The scanner found no direct use of RSA, ECDSA, ECDH or any other public-key primitive in the project's Rust code. The only quantum-vulnerable public-key use it found is TLS, through rustls. It found no post-quantum algorithms either, so the repository is not post-quantum ready.

**Quantum-vulnerable uses (TLS):**
- `src-tauri/src/utils/network.rs` line 54 builds a rustls `ClientConfig` with the `ring` default crypto provider. It is used for package downloads. I did not see a post-quantum key-exchange group configured in this call. Classical TLS key exchange (ECDHE/X25519) and certificate signatures (RSA/ECDSA) are what a quantum computer breaks.
- `src-tauri/src/feat/clash.rs` line 143 opens a TLS session with `tokio_rustls` `TlsConnector.connect`. It has the same exposure.

The scanner doesn't fix the exact key-exchange or signature algorithm at either call, so I labelled both "unknown".

**Not affected:**
- AES-256-GCM in `config/encrypt.rs` is symmetric. It is not broken by quantum computers at this key size.
- SHA-256 hashing is also not affected.
- The `getrandom` and `randomUUID` calls are random number generation, not public-key cryptography. The `randomUUID` call is in a non-Rust script, so it is out of scope.

**Caveat:** this rests on the scanner's inventory (19 findings). I didn't read the source files myself, so a public-key use the scanner missed would not appear here.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```