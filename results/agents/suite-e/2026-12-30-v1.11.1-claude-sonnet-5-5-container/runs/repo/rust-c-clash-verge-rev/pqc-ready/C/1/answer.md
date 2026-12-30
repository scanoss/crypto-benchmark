No. The repository has no post-quantum cryptography, and it has two uses of quantum-vulnerable public-key cryptography. Both are TLS client setups in Rust. I took them from the scanner's inventory and did not open the source files to check them.

**Quantum-vulnerable public-key uses**
- `src-tauri/src/utils/network.rs`, line 54. `rustls::ClientConfig::builder_with_provider` is used with the `ring` default crypto provider. It sets up the TLS client for downloads (`NetworkManager`, from `upgrade_core`) with webpki root certificates. The code doesn't fix the algorithms. Standard TLS 1.2 and 1.3 key exchange (ECDHE/X25519) and certificate signatures (RSA/ECDSA) are all broken by a quantum computer. I saw no sign of a post-quantum or hybrid key-exchange group being configured.
- `src-tauri/src/feat/clash.rs`, line 143. `connector.connect(server_name, stream)` is a `tokio-rustls` TLS handshake in `test_delay`. It has the same exposure.

**Everything else is not broken by a quantum computer**
- SHA-256 is used in `config/dns.rs`, `core/runtime_bundle.rs` and the JavaScript build scripts. Those scripts are outside the Rust scope.
- AES-256-GCM is used in `config/encrypt.rs`, lines 20 and 36.
- The random-number generators (`getrandom`) are used in several files.

The inventory found no direct use of RSA, ECDSA, Ed25519, ECDH or DH in the project's own code.

**What to do:** Check which rustls version and crypto provider the project uses. Then enable a hybrid post-quantum key exchange (X25519MLKEM768) for these two TLS paths. Certificate signatures stay classical until the servers and CAs they connect to support post-quantum certificates.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```