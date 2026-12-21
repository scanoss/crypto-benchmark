**The scanner found no direct use of quantum-vulnerable public-key cryptography in this repository.** It found no RSA, ECDSA, Ed25519, ECDH, DH or DSA calls. It reported 56 findings, all in the project's own code. They are SHA-256 hashing (25), HMAC-SHA256 (6), random number generation (17), and TLS and certificate setup (8). Hashes, HMAC and random number generation are not broken by a quantum computer in the way public-key schemes are.

The repository still depends on public-key cryptography through TLS, and that is not post-quantum. The Rust code builds TLS clients with `rustls` and `hyper-rustls`. A TLS handshake negotiates its key exchange and verifies certificate signatures with classical schemes. Which schemes it uses depends on the `rustls` and `ring` defaults, which I did not inspect. Those schemes are normally ECDHE, such as X25519, with RSA or ECDSA certificates, and a quantum computer breaks all of them. I list the two places where a TLS client is built or configured. Both are marked unreachable by the scanner.

Other findings I did not list as uses:
- `src-tauri/src/lib.rs:603` and `src-tauri/src/proxy/forwarder.rs` (lines 7746, 9220, 9329) only install the `ring` crypto provider. The last three are in tests. This is configuration, not a call that opens a session.
- `src-tauri/src/proxy/hyper_client.rs:62-63` and `:622` load trust roots (`with_webpki_roots`, `load_native_certs`). I reported lines 62-63 only as part of the TLS connector builder, not as a separate certificate use. I did not report line 622.

**Readiness:** the code does not call any public-key primitive directly. It is not post-quantum ready, because its TLS connections would use classical key exchange and certificate signatures. Migrating means moving the `rustls` setup to a hybrid or post-quantum key exchange once the provider supports one.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```