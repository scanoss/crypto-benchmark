**The repository is not ready for post-quantum cryptography, but the exposure is small and sits entirely in TLS.** The code never calls RSA, ECDSA, Ed25519, X25519, ECDH, DH or DSA itself. All other findings are SHA-256, HMAC-SHA256 and random-number generation. A quantum computer does not break those the way it breaks public-key cryptography.

The public-key exposure is in two TLS client setups. TLS key exchange and server-certificate signatures depend on algorithms such as ECDHE/X25519 and RSA/ECDSA. Quantum computers break all of these.

- **`src-tauri/src/proxy/hyper_client.rs`, lines 62–66:** `HttpsConnectorBuilder::new().with_webpki_roots()` builds an HTTPS connector that verifies servers against the Mozilla root certificates.
- **`src-tauri/src/proxy/hyper_client.rs`, lines 625–627:** `rustls::ClientConfig::builder().with_root_certificates(...)` builds the TLS client. This is the second TLS client.

I did not claim these related lines, which only configure or load TLS:
- `src-tauri/src/lib.rs:603` installs the rustls ring crypto provider.
- `src-tauri/src/proxy/forwarder.rs` lines 7746, 9220 and 9329 install the same provider in tests.
- `hyper_client.rs:622` loads the system certificates.

The inventory marks all of these findings as unreachable from the application's entry points. I did not check this beyond the inventory.

My text search for public-key names was cut off at 60 matches, and the ones shown were irrelevant (`String::new` and the like). My conclusion that there is no direct public-key code rests on the scanner inventory. I did not check whether the project's rustls or ring versions offer post-quantum key exchange.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 66], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 627], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"}
]}
```