The repository is not post-quantum ready, but its exposure is limited to TLS. I found no direct use of RSA, ECDSA, Ed25519, X25519 or DH in the project's own Rust code. The only quantum-vulnerable public-key use I saw is TLS, which uses rustls with the `ring` provider. TLS key exchange and server certificate signatures are classical (ECDHE/X25519 and RSA/ECDSA), and a quantum computer breaks those. I didn't see any post-quantum or hybrid key-exchange configuration.

The TLS uses I found are:
- `hyper_client.rs:62-66` builds a hyper-rustls HTTPS connector. This is the shared HTTPS client.
- `hyper_client.rs:625-627` builds the rustls `ClientConfig` and the tokio-rustls `TlsConnector` (the root store is loaded just above it).
- `hyper_client.rs:429-433` does a TLS handshake to the upstream host.
- `hyper_client.rs:535-539` does a TLS handshake to an HTTPS proxy.

I did not report several other things:
- **`reqwest` clients:** the project builds many `reqwest::Client` instances. `Cargo.toml` enables `rustls-tls`, so these also use TLS. I didn't claim them, because the call sites don't show a TLS operation.
- **`rustls::crypto::ring::default_provider().install_default()`:** this appears at `lib.rs:603` and in tests. It selects the provider and doesn't open a session, so I left it out.
- **SHA-256 and HMAC-SHA256:** these are hashes and MACs, which a quantum computer doesn't break in the same way.
- **SSH:** the `ssh` mentions are only strings and test fixtures, not calls.

My searches were pattern matches and I read only the TLS call sites. I can't rule out a use whose names I didn't search for.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 66], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 628], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [429, 433], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [535, 539], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```