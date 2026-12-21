No, the repository is not ready for post-quantum cryptography. It has no application-level RSA, ECDSA, Ed25519, ECDH or DH calls. Its quantum-vulnerable public-key use is TLS, and that TLS is set up only through classical `rustls` (with the `ring` provider) and `reqwest` with `rustls-tls`. Nothing enables a post-quantum or hybrid key exchange.

I found three places where the code itself opens a TLS context or session:

- **`src-tauri/src/proxy/hyper_client.rs:62-66`**: `HttpsConnectorBuilder` with webpki roots builds the global hyper HTTPS client.
- **`src-tauri/src/proxy/hyper_client.rs:625-628`**: `rustls::ClientConfig::builder()` creates the TLS client context, with certificate verification against webpki and native roots.
- **`src-tauri/src/proxy/hyper_client.rs:431-433` and `537-539`**: `TlsConnector.connect` performs the TLS handshake, once to the upstream host and once to the proxy.

Other uses I checked:

- **Hashing:** SHA-256 and HMAC-SHA256 appear in several files (the OAuth PKCE challenge, `coding_plan.rs` signing, cache keys). They are symmetric primitives that a quantum computer does not break, so I left them out.
- **`reqwest` clients:** The builder and `Client::new` calls in `http_client.rs`, `global_proxy.rs`, `hermes.rs` and the tests also use rustls-based TLS. I did not list each one, because I only saw the builder configuration and not the handshake call. The same TLS exposure applies to them.
- **`rustls::crypto::ring::default_provider().install_default()`** in `lib.rs` and `forwarder.rs` only selects the crypto provider, so I did not count it as a use.
- **Keys and certificates:** I found no RSA, ECDSA, Ed25519 or X.509 calls in the project's own code.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 66], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 627], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 433], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 539], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"}
]}
```