**The repository is not ready for post-quantum cryptography, but its exposure is small.** The inventory shows no direct use of RSA, ECDSA, Ed25519, X25519, ECDH or DH. Every other finding is SHA-256, HMAC-SHA-256 or random-number generation. A quantum computer doesn't break those the way it breaks public-key schemes. I checked only the inventory, not the source files.

The one public-key exposure is TLS through `rustls`, `hyper-rustls` and `tokio-rustls`. A TLS handshake does a key exchange and certificate signature checks. With the default classical suites, both are quantum-breakable. The code doesn't name the algorithms, so I list them as "unknown". The inventory marks all of these call sites unreachable, so I can't confirm the application reaches them.

TLS contexts and sessions opened in `src-tauri/src/proxy/hyper_client.rs`:
- **Line 62-63:** `HttpsConnectorBuilder::new().with_webpki_roots()` builds the HTTPS connector.
- **Line 431-432:** `tls_connector.connect(server_name, stream)` opens a TLS session.
- **Line 537-538:** `tls_connector.connect(server_name, tcp)` opens a TLS session.
- **Line 625:** `rustls::ClientConfig::builder()` creates the TLS client configuration.

I left out the `rustls::crypto::ring::default_provider().install_default()` calls. They are in `src-tauri/src/lib.rs` (line 603) and `src-tauri/src/proxy/forwarder.rs` (lines 7746, 9220, 9329). They only install the crypto provider. They don't perform an operation or open a session. I also left out the root-certificate loading at lines 622-623 of `hyper_client.rs`. It loads and stores trust anchors but doesn't verify a signature.

**Migration:** Moving to post-quantum TLS means using a `rustls` provider or version that offers hybrid key exchange, such as X25519 combined with ML-KEM. Certificate signatures stay classical until the web PKI moves.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 432], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 538], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```