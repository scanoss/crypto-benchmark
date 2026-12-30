**Not ready.** The repository's only quantum-vulnerable public-key use is TLS, which sets up its sessions with classical key exchange and certificate signatures. I found no direct RSA, ECDSA, Ed25519, X25519 or DH calls in the Rust source. I also found no post-quantum or hybrid key exchange configured.

The TLS uses are all through rustls, with the `ring` crypto provider and webpki and native root certificates:

- `proxy/hyper_client.rs:62-66` builds the hyper HTTPS connector (`HttpsConnectorBuilder`), which opens TLS sessions to upstream providers.
- `proxy/hyper_client.rs:625-628` creates the rustls `ClientConfig` and `TlsConnector`, with the root store built at lines 618-624.
- `proxy/hyper_client.rs:428-433` does the TLS handshake for the CONNECT tunnel.
- `proxy/hyper_client.rs:534-539` does the TLS handshake to an HTTPS proxy.
- `lib.rs:603` installs the rustls `ring` default crypto provider.
- `proxy/http_client.rs:283-284` builds the reqwest client (`base_builder`), and the `rustls-tls` feature is enabled in `Cargo.toml` for HTTPS.
- `commands/settings.rs:357-364` and `commands/settings.rs:432-439` run the updater `check()`. It fetches over TLS and verifies a minisign (Ed25519) signature using the `pubkey` in `tauri.conf.json`. The verification happens inside `tauri-plugin-updater`, not in this repo's own code. I did not see a signing or verifying call in the project source.

The other reqwest clients (for example `commands/global_proxy.rs:112`, `commands/hermes.rs:116`, `deeplink/icon_fetch.rs:329`) also use TLS, but I did not list each one. Test-only `rustls` provider installs in `proxy/forwarder.rs` are also left out.

SHA-256 is used in many places, including `live/engine.rs`, `pi_config/mod.rs` and the OAuth PKCE challenges in `codex_oauth_auth/browser.rs` and `agy_account/oauth.rs`. It is a hash, which Grover's algorithm weakens only slightly, so I did not count it as quantum-broken.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 66], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 628], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [428, 433], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [534, 539], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/http_client.rs", "lines": [283, 284], "algorithm": "unknown", "what": "protocol", "verdict": "quantum-vulnerable"},
{"component": "", "file": "src-tauri/src/commands/settings.rs", "lines": [361, 364], "algorithm": "Ed25519", "what": "signature", "verdict": "quantum-vulnerable"},
{"component": "", "file": "src-tauri/src/commands/settings.rs", "lines": [436, 439], "algorithm": "Ed25519", "what": "signature", "verdict": "quantum-vulnerable"}
]}
```