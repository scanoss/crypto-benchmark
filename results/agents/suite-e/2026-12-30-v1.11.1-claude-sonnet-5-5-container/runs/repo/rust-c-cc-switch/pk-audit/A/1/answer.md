I audited the Rust source for public-key cryptography. The project has no key exchange, signature or certificate code of its own. All of it comes from TLS libraries, and the TLS algorithms aren't named anywhere in the source.

**Inventory**
- **TLS client contexts:**
  - `proxy/hyper_client.rs:62-63` builds a rustls HTTPS connector (`HttpsConnectorBuilder`) with webpki roots.
  - `proxy/hyper_client.rs:618-628` builds a rustls `ClientConfig`. It loads the webpki and native root certificates and then makes a `TlsConnector`.
  - `lib.rs:603` installs the rustls `ring` crypto provider. The test code at `proxy/forwarder.rs:7746`, `9220` and `9329` does the same.
- **Algorithm choice:** The source never sets a key-exchange or signature algorithm. The negotiated algorithms depend on the `ring` provider's defaults and on the server. These are typically X25519 or P-256 for key exchange, and ECDSA or RSA for certificate signatures. I didn't see this in the source, so I mark the algorithm "unknown". I flag these uses because I can't show that they limit TLS to P-384, RSA-3072 or ML-KEM.
- **Updater:** `lib.rs:665` registers `tauri_plugin_updater`. The updater verifies signatures with a `pubkey` from the config file. I didn't inspect that config, so I can't name its algorithm. The call is a plugin registration, not a visible signature operation, so I haven't claimed it.
- **Hashes and MACs:** There are many SHA-256 and HMAC-SHA256 uses, such as `services/s3.rs:92-101` and `services/coding_plan.rs:1369-1378`. They aren't public-key algorithms and I haven't claimed them.

**Plan (nothing changed yet)**
1. Confirm which key-exchange groups and signature schemes the rustls `ring` provider offers. Then decide whether to move to a provider with ML-KEM hybrid support.
2. Pin the TLS key-exchange groups explicitly in `hyper_client.rs`, so the source states the choice.
3. Check the updater `pubkey` format, since it is probably Ed25519 (minisign). If it is, plan a migration to ML-DSA once the plugin supports it.
4. Re-run this audit after the changes.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 628], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [618, 623], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/lib.rs", "lines": [603, 603], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```