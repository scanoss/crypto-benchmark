I found no key generation, signing, or certificate parsing in the project's own Rust code. Its only public-key use is TLS, which it gets through rustls and reqwest. It never picks a key-exchange or signature algorithm itself. I listed every TLS context it opens and flagged each one.

**Inventory**

| Location | What it does | Verdict |
|---|---|---|
| `src-tauri/src/utils/network.rs:52-60` | Builds a rustls client config with the `ring` provider, `with_safe_default_protocol_versions` and webpki root certificates. | flagged |
| `src-tauri/src/utils/network.rs:77-86` | Builds the reqwest client with the rustls backend and the preconfigured webpki config. | flagged |
| `src-tauri/src/utils/network.rs:99-103` | Turns off certificate and hostname validation when `accept_invalid_certs` is set. | flagged |
| `src-tauri/src/feat/clash.rs:139-143` | Opens a `tokio_rustls::TlsConnector` session. | flagged |
| `src-tauri/src/core/backup.rs:106-109` | Builds the WebDAV client with rustls and certificate validation off. | flagged |
| `src-tauri/src/cmd/media_unlock_checker/mod.rs:16-21` | Builds a rustls client with certificate and hostname validation off. | flagged |

- **Why flagged:** The negotiated key exchange and certificate signature algorithms are not pinned in the code. The `ring` provider's defaults include X25519, P-256, ECDSA P-256 and RSA, none of which is on your allowed list. I list the algorithm as "unknown" because the code doesn't fix one. None of these uses pins P-384, RSA-3072, ML-KEM or ML-DSA, so I found nothing I could mark "allowed".
- **Certificate validation:** Four of these (`network.rs`, `backup.rs`, `media_unlock_checker`, and the `danger_accept_invalid_certs` option in `prfitem.rs`) can turn off certificate checking. That is a separate weakness to fix.
- **Not public-key, left out of the claims:** `config/dns.rs:48` and `core/runtime_bundle.rs:121` compute SHA-256. `config/encrypt.rs:20` and `:36` use AES-256-GCM. The SSH references in `runtime_bundle.rs` only stage key files, so they aren't uses.

**Plan (nothing changed yet)**
1. Pin the rustls provider's `kx_groups` and signature algorithms to P-384, and move to a post-quantum provider with hybrid ML-KEM once it's available. Do this in `build_webpki_rooted_tls_config`.
2. Reuse that one config for the reqwest clients in `backup.rs` and `media_unlock_checker`, and for the raw connector in `feat/clash.rs`.
3. Remove or gate the `danger_accept_invalid_*` calls.
4. Check that the servers these clients talk to still negotiate with the narrower set, since the clients connect to third-party hosts. Ask whether a hybrid or fallback mode is acceptable.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [52, 60], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [77, 86], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [99, 103], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [106, 109], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [16, 21], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```