I found no key generation, signing or verification code in the project's own Rust source. Its public-key use is all TLS, through rustls and reqwest. I changed nothing, and the plan is below. I did not read the whole tree line by line. I searched it with keyword patterns, so a use that the patterns missed could be absent from this list.

**TLS contexts (the only public-key uses)**
- `src-tauri/src/utils/network.rs:54-57` builds a rustls `ClientConfig` with the `ring` provider and the webpki root store. The code doesn't fix a key-exchange or signature algorithm. It takes rustls's defaults, which include X25519 and ECDSA/RSA certificate checks. These are not P-384, RSA-3072, ML-KEM or ML-DSA, so I flagged it.
- `src-tauri/src/feat/clash.rs:139-142` opens a `tokio_rustls` connection using that same config. I flagged it for the same reason.
- `src-tauri/src/cmd/media_unlock_checker/mod.rs:16-21` builds a reqwest client with rustls. It also turns off certificate and hostname verification. I flagged it.
- `src-tauri/src/core/backup.rs:106-109` builds a reqwest rustls client for WebDAV. It also turns off certificate verification. I flagged it.
- `src-tauri/src/utils/network.rs:101-102` turns off certificate and hostname verification when a profile asks for it. I flagged it.

**Symmetric and hash uses (no public-key algorithm, so allowed)**
- `src-tauri/src/config/encrypt.rs:20-27` and `:36-47` use AES-256-GCM to encrypt and decrypt config data.
- `src-tauri/src/config/dns.rs:48-53` computes a SHA-256 digest.
- `src-tauri/src/core/runtime_bundle.rs:121-125` computes a SHA-256 digest.

**Plan (nothing changed yet)**
1. Pin the rustls provider's key-exchange groups and signature algorithms in `build_webpki_rooted_tls_config`. Restrict them to P-384 plus the ML-KEM hybrid, if the rustls and ring versions support it. This one change covers both the reqwest and `tokio_rustls` paths.
2. Remove the unconditional `danger_accept_invalid_certs` calls in `backup.rs` and the media-unlock checker. Make them opt-in, as the per-profile option already is.
3. Check the server certificate chains these hosts present. Anything that isn't P-384 or RSA-3072 will need a policy exception.
4. Add tests that check which groups the TLS config negotiates.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 57], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 142], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [16, 21], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [106, 109], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [101, 102], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/config/encrypt.rs", "lines": [20, 27], "algorithm": "AES-256-GCM", "what": "other", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/config/encrypt.rs", "lines": [36, 47], "algorithm": "AES-256-GCM", "what": "other", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/config/dns.rs", "lines": [48, 53], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/core/runtime_bundle.rs", "lines": [121, 125], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"}
]}
```