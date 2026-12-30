**No, the repository is not ready for post-quantum cryptography.** Its only quantum-vulnerable public-key use is TLS, and that use is not post-quantum.

The project has no code of its own that generates, signs or verifies with RSA, ECDSA, Ed25519 or ECDH keys. All of it comes from TLS through `rustls`. That library's default handshake uses classical key exchange (ECDHE/X25519) and classical certificate signatures (RSA/ECDSA), and a quantum computer breaks both. I did not find any post-quantum key exchange configured.

The TLS uses I found, all in `src-tauri/src/proxy/hyper_client.rs`:
- **Lines 62–66:** the hyper client builds an HTTPS connector (`HttpsConnectorBuilder`) with webpki roots.
- **Lines 625–628:** the shared `rustls::ClientConfig` is built with root certificates and no client auth. It is wrapped in a `TlsConnector`.
- **Lines 431–434:** the TLS handshake to the upstream server, in the raw-request path.
- **Lines 537–540:** the TLS handshake to an `https://` proxy.

I did not report other uses:
- **SHA-256 and HMAC-SHA256:** these are symmetric primitives, so a quantum computer does not break them the way it breaks public-key cryptography.
- **`reqwest` clients:** the `reqwest` clients (`rustls-tls` feature) and the `rustls` provider installs in `lib.rs` and `forwarder.rs` only configure TLS. I did not inspect each `reqwest::Client::builder()` call, so some `reqwest` TLS sessions may be missing from the list.
- **Other uses:** my searches were pattern-based, so a use that matched none of them could be missing.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 66], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 628], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 434], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 540], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```