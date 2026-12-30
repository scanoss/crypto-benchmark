This repository is not ready for post-quantum cryptography, but the exposure is limited to TLS. The scanner found no direct use of RSA, ECDSA, Ed25519, X25519, ECDH or DH in the Rust source. Its 67 findings are SHA-256 hashing, HMAC-SHA-256, random number generation, and rustls/TLS setup. SHA-256 and HMAC are not broken by a quantum computer, so I left them out.

The quantum-vulnerable uses come in through TLS in `src-tauri/src/proxy/hyper_client.rs`. rustls negotiates an elliptic-curve key exchange and checks certificate signatures, and both are broken by a quantum computer. The call does not name the algorithm, so I recorded it as "unknown".

- **Lines 62–63:** the `hyper_rustls` HTTPS connector is built with the bundled web PKI root certificates.
- **Line 625:** a `rustls::ClientConfig` is built.
- **Lines 431–432 and 537–538:** a TLS client handshake is opened with `tls_connector.connect`.
- **Lines 622–623:** the system root certificates are loaded and added to the trust store. These are certificate parsing, which I took to be the signature side.

The scanner marks all of these as unreachable from the application's entry points. That may be a limit of its call-graph analysis rather than proof the code is dead, since the proxy is plausibly live. I did not check this by reading the code.

Three other findings are not counted as uses:

- **`src-tauri/src/lib.rs` line 603:** installs the rustls provider (a configuration step).
- **`src-tauri/src/proxy/forwarder.rs` lines 7746, 9220 and 9329:** the same provider install, inside tests.

I did not read the source files myself. A broad text search returned only noise, so this answer rests on the scanner's inventory.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 432], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 538], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [622, 623], "algorithm": "unknown", "what": "certificate", "verdict": ""}
]}
```