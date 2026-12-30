The repository is not ready for post-quantum cryptography, but the exposure is small. The only quantum-vulnerable public-key use I found is TLS through rustls, and all of it is in `src-tauri/src/proxy/hyper_client.rs`.

The inventory lists no direct RSA, ECDSA, Ed25519, X25519 or ECDH calls. The rest of its findings are SHA-256, HMAC-SHA-256 and CSPRNG calls, which a quantum computer does not break in the same way.

The TLS uses are:
- **Line 62:** `HttpsConnectorBuilder::new()` builds an HTTPS connector.
- **Lines 431–432 and 537–538:** `TlsConnector.connect(...)` opens client TLS sessions.
- **Line 625:** `rustls::ClientConfig::builder()` creates the TLS client configuration.
- **Line 623:** `add_parsable_certificates` parses X.509 root certificates.

TLS key exchange and certificate signatures are classical ECDH/RSA/ECDSA, which a quantum computer breaks. The source does not fix which algorithms are negotiated, so I list them as "unknown". I did not open the files to confirm this, and I did not check the dependency versions for post-quantum key exchange support.

The scanner marks all of these as unreachable from the application's entry points, so the live exposure may be smaller than the list suggests. I left out the `install_default()` calls (`lib.rs` line 603 and three in `forwarder.rs` test code), because they only select the `ring` crypto provider and do not open a session.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 62], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 432], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 538], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [623, 623], "algorithm": "unknown", "what": "certificate", "verdict": ""}
]}
```