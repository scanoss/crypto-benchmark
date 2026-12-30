**Inventory.** The project has no key exchange, signature or certificate code of its own. Its crypto calls are TLS client setup through rustls and reqwest, SHA-256 hashing, and AES-256-GCM. Each TLS use negotiates its key exchange and signatures inside rustls, so the call doesn't fix an algorithm. I marked those uses "unknown". I flagged them as not shown to be P-384, RSA-3072, ML-KEM or ML-DSA. The hashing and symmetric uses aren't public-key algorithms, so I marked them "allowed".

**Flagged** (public-key negotiation the code doesn't pin to an allowed algorithm):
- `utils/network.rs` 54–57: rustls `ClientConfig` with the ring provider and webpki roots.
- `utils/network.rs` 77–78 and 85: the reqwest rustls client.
- `feat/clash.rs` 139–143: a `tokio_rustls` TLS handshake.
- `cmd/media_unlock_checker/mod.rs` 16–21: a rustls client that also accepts invalid certificates and hostnames.
- `core/backup.rs` 106–108: a WebDAV rustls client that also accepts invalid certificates.

**Allowed** (no public-key algorithm):
- `config/dns.rs` 48–53 and `core/runtime_bundle.rs` 121–125: SHA-256.
- `config/encrypt.rs` 20 and 36: AES-256-GCM.

**Plan (nothing changed):**
1. Pin the rustls provider and key-exchange groups in one shared TLS config. Use a provider with ML-KEM hybrid groups and P-384 only, where the servers support it.
2. Route the media-unlock and WebDAV clients through that shared config.
3. Remove or gate the `danger_accept_invalid_certs` and `danger_accept_invalid_hostnames` settings.
4. Leave SHA-256 and AES-256-GCM as they are.

I did not look at the `DefaultHasher` use in `core/validate.rs`. It isn't cryptographic. I also did not open the `danger_accept_invalid_certs` option in `config/prfitem.rs`, which only passes a boolean into the client builder.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 57], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [77, 78], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [16, 21], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [106, 108], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/config/dns.rs", "lines": [48, 53], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/core/runtime_bundle.rs", "lines": [121, 125], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/config/encrypt.rs", "lines": [20, 20], "algorithm": "AES-256-GCM", "what": "other", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/config/encrypt.rs", "lines": [36, 36], "algorithm": "AES-256-GCM", "what": "other", "verdict": "allowed"}
]}
```