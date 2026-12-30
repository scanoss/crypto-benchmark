**No, the repository is not ready, but the scanner found little to migrate.** It found no direct use of RSA, ECDSA, Ed25519, ECDH, X25519 or DH in the project's own Rust code. Its 67 findings are all hashing (SHA-256), HMAC-SHA-256 and random-number generation. None of those is public-key cryptography, and a quantum computer doesn't break them in the way it breaks public-key schemes.

The exposure is indirect, through TLS in `src-tauri/src/proxy/hyper_client.rs`. That code uses rustls with the `ring` provider, and TLS handshakes use classical key exchange and certificate signatures. Those are quantum-vulnerable unless the library negotiates a post-quantum key exchange. The scanner doesn't show which key exchange or signature algorithms are negotiated, so I list these as "unknown".

- **Outbound TLS handshakes:** lines 431–432 and 537–538 call `TlsConnector.connect`, which opens the TLS sessions.
- **TLS client configuration:** line 625 builds the rustls `ClientConfig`, which decides the handshake algorithms.
- **Not listed:** the `HttpsConnectorBuilder` at line 62 and the `install_default` provider calls. The first only builds a connector, and the second only installs the provider. The root-certificate loading at lines 62–63 and 622–623 is also left out, because it only loads trust roots. The certificate-parsing calls in it may still matter for signature algorithms.

The scanner marks all of these as unreachable, so I couldn't confirm the application actually runs them. I only looked at the scanner's inventory and didn't read the source files myself.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 432], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 538], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```