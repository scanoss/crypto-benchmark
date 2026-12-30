No, the repository isn't ready for post-quantum cryptography. Its only quantum-vulnerable public-key use is TLS through rustls, and nothing in the code sets post-quantum algorithms.

I searched the project's own `.rs` files for key generation, signing, RSA/EC/Ed25519/X25519, SSH, certificate parsing and TLS. The other cryptography I found is SHA-256 hashing and HMAC-SHA256, which Shor's algorithm doesn't break. It is not in the list.

The TLS uses are all client-side:
- **`src-tauri/src/proxy/hyper_client.rs`, lines 625–628:** this builds the rustls `ClientConfig` and `TlsConnector`. It loads webpki roots and native roots, so server authentication relies on certificate signatures (RSA or ECDSA).
- **`src-tauri/src/proxy/hyper_client.rs`, lines 431–434:** the TLS handshake with the upstream server. It uses an ephemeral key exchange (typically ECDHE/X25519) and certificate signature verification.
- **`src-tauri/src/proxy/hyper_client.rs`, lines 537–540:** the TLS handshake with an `https://` proxy, with the same exposure.
- **Provider installs:** `src-tauri/src/lib.rs` line 603 and `src-tauri/src/proxy/forwarder.rs` lines 7746, 9220 and 9329 install rustls's `ring` crypto provider. I left them out of the claims, because installing a provider isn't itself a handshake. Lines 7746, 9220 and 9329 sit in the later part of the file, which I assume is test code but didn't check.

I only searched by pattern. HTTPS made through `reqwest::Client` (for example in `commands/global_proxy.rs`, `commands/hermes.rs` and `commands/misc.rs`) also relies on TLS. I didn't open those call sites, so I haven't reported them as claims. They are likely further quantum-vulnerable uses of the same kind.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 628], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 434], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 540], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"}
]}
```