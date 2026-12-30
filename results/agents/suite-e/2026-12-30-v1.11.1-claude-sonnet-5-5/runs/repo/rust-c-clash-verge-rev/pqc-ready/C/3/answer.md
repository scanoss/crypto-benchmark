**Short answer:** No. The repository isn't post-quantum ready, but its exposure is small. The scanner found no direct use of RSA, ECDSA, Ed25519, ECDH, X25519 or DH in the project's Rust code. The only quantum-vulnerable public-key cryptography is in two places where the code opens TLS sessions through rustls. I relied on the scanner's inventory and did not read the source files myself.

**Quantum-vulnerable public-key use (TLS via rustls):**
- `src-tauri/src/utils/network.rs`, line 54, builds a rustls `ClientConfig` with the `ring` crypto provider. The `ring` provider's default TLS 1.2 and 1.3 handshake uses ECDHE (X25519 or P-256) for key exchange. It also verifies server certificate signatures (RSA or ECDSA). A quantum computer breaks both. The call chain shows it is reachable from the core-upgrade download.
- `src-tauri/src/feat/clash.rs`, line 143, calls `TlsConnector.connect` from tokio-rustls in the delay test. The same handshake key exchange and certificate verification apply.

I did not check whether either site enables a post-quantum hybrid key exchange such as X25519MLKEM768. The `ring` provider doesn't offer one by default.

**Not affected by a quantum computer:**
- AES-256-GCM in `src-tauri/src/config/encrypt.rs` (lines 20 and 36). Symmetric encryption at 256 bits is considered adequate.
- SHA-256 in `src-tauri/src/config/dns.rs` (line 48) and `src-tauri/src/core/runtime_bundle.rs` (line 121). I did not list the JavaScript build scripts, because they are outside the Rust scope.
- Random number generation through `getrandom` in `encrypt.rs`, `owner_identity.rs`, `service.rs`, `dirs.rs` and `server.rs`.

**To migrate:** move the rustls configuration to a provider and version that supports a hybrid post-quantum key exchange. Certificate signatures will stay classical until the web PKI changes.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```