No. The repository isn't ready for post-quantum cryptography. Its only quantum-vulnerable public-key use is TLS, and that TLS carries no post-quantum key exchange. I found no signing, no RSA or elliptic-curve calls, and no SSH or key or certificate generation in the project's own code.

**TLS uses**

- **Quantum-vulnerable:** each TLS session negotiates its key exchange and authenticates the server's certificate chain with classical public-key algorithms (ECDHE/X25519 and RSA/ECDSA). A quantum computer breaks both.
- **Where TLS comes from:** `rustls` 0.23 with the `ring` provider, via `hyper-rustls`, `tokio-rustls` and `reqwest` with `rustls-tls`. None of it is configured for a post-quantum key exchange.
- **Algorithm label:** the code doesn't name an algorithm, so I labelled each claim "unknown". The key-exchange and signature algorithms come from the library defaults.

Each of these is a TLS context or session that the code opens:

- `proxy/hyper_client.rs`
  - Lines 62–66 build the HTTPS connector.
  - Lines 625–628 build the shared rustls `ClientConfig` and `TlsConnector`.
  - Lines 431–434 run the TLS handshake to the origin.
  - Lines 537–540 run the TLS handshake to an HTTPS proxy.
- `reqwest` clients, which use rustls for any `https` URL:
  - `proxy/http_client.rs` lines 283–294.
  - `commands/global_proxy.rs` lines 112–117.
  - `deeplink/icon_fetch.rs` lines 329–335, which also sets `https_only`.
  - `services/mcp_connectivity.rs` lines 202–206.
  - `services/claude_account/login.rs` lines 138–142.
- `lib.rs` line 603 installs the rustls `ring` crypto provider. That is setup rather than a use, so I left it out of the claims.

**Not counted**

- **Hashing and HMAC:** SHA-256 and HMAC-SHA256 are used in many places. Quantum computers don't break them, so I left them out.
- **OAuth and PKCE:** these are protocol flows over TLS and add no separate public-key operation.
- **Other `reqwest` clients:** I didn't claim the test clients or the local `no_proxy` probe clients. These include `hermes.rs:116`, which probes a local server at an HTTP URL.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 66], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 628], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 434], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 540], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/http_client.rs", "lines": [283, 294], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/commands/global_proxy.rs", "lines": [112, 117], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/deeplink/icon_fetch.rs", "lines": [329, 335], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/services/mcp_connectivity.rs", "lines": [202, 206], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/services/claude_account/login.rs", "lines": [138, 142], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```