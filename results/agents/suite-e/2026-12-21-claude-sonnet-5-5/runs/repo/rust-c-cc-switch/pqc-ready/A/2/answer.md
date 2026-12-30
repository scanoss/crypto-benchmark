No, the repository isn't ready for post-quantum cryptography. It has no direct use of RSA, ECDSA, Ed25519, X25519 or DH. Its only quantum-vulnerable public-key use is TLS client sessions through rustls.

The TLS sessions use rustls with the `ring` crypto provider. They are in `src-tauri/src/proxy/hyper_client.rs`:
- **Lines 625–628:** `rustls::ClientConfig::builder()` creates the TLS client context. It loads webpki and native root certificates and wraps them in a `TlsConnector`. Certificate verification and key exchange are done by rustls. Nothing in the source fixes the algorithm, so I recorded it as "unknown".
- **Lines 431–434:** `tls_connector.connect(...)` opens a TLS session to the upstream HTTPS host.
- **Lines 537–540:** `tls_connector.connect(...)` opens a TLS session to an HTTPS proxy.

The standard TLS 1.2/1.3 handshakes this implies use classical key exchange (ECDHE/X25519) and certificate signatures (RSA/ECDSA). A quantum computer breaks both. I didn't see code that enables a post-quantum or hybrid key exchange.

I looked at these and left them out:
- `rustls::crypto::ring::default_provider().install_default()` (`lib.rs:603`, `forwarder.rs:7746`, `9220` and `9329`). This only installs the crypto provider. The `forwarder.rs` hits are in test code.
- The SHA-256 and HMAC-SHA256 uses (PKCE challenges, S3 and Volcano request signing, content hashes). These are symmetric or hash primitives, and quantum computers don't break them in the same way.
- The `reqwest` clients, including `commands/global_proxy.rs` and `commands/hermes.rs`. They use rustls underneath, but I saw no direct TLS configuration call there.

I only checked the Cargo dependencies and searched by name. My searches could have missed a use that goes through an indirect path, such as the `tauri-plugin-updater` signature check. That check would use a signature scheme I haven't seen in the source.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 628], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 434], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 540], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```