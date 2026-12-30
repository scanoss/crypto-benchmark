The project has no direct key-exchange, signature or certificate-handling code. Its only public-key use is TLS through rustls and reqwest. I read the Rust sources only, and I didn't read the media-unlock or backup call sites, which are listed by line from search hits.

**Findings**
- **TLS client contexts:** the rustls `ClientConfig` is built with the `ring` provider, the safe default protocol versions and the webpki root store (`network.rs:54-57`). The code doesn't pin a key-exchange group or signature algorithm. The rustls defaults include X25519 and ECDSA P-256, and servers may present RSA or Ed25519 certificates. Nothing guarantees P-384, RSA-3072, ML-KEM or ML-DSA, so I flagged each of these.
- **Other TLS call sites:**
  - The reqwest rustls client (`network.rs:77-82`) is flagged for the same reason.
  - The raw `TlsConnector` handshake (`feat/clash.rs:139-143`) is flagged for the same reason.
  - `core/backup.rs:107-108` and `cmd/media_unlock_checker/mod.rs:17-21` build reqwest rustls clients that accept invalid certificates. They are flagged, and they also skip certificate verification.
- **Not public-key, so not claimed:** SHA-256 in `config/dns.rs:48` and `core/runtime_bundle.rs:121`, and AES-256-GCM in `config/encrypt.rs:20,36`. They are outside the question.

**Plan (nothing changed yet)**
1. Pin the rustls provider's key-exchange groups and signature schemes. Keep P-384 and RSA-3072 or larger, and add ML-KEM hybrids once the provider supports them.
2. Remove or gate `danger_accept_invalid_certs` in the backup and media-unlock clients.
3. Add tests that check the negotiated group.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 57], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [77, 85], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [106, 108], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [17, 21], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```