I found no key exchange, signature or certificate code that this project implements itself. Its cryptography is a TLS client, one update-signature check, AES-GCM encryption of config values and SHA-256 hashing. I made no changes, so the plan below is only a plan.

**Inventory and verdicts**
- **TLS client sessions.** These are at `utils/network.rs:52-58` (rustls with the ring provider and webpki roots), `utils/network.rs:77`, `feat/clash.rs:139`, `cmd/media_unlock_checker/mod.rs:17` and `core/backup.rs:107`. The source doesn't fix the key-exchange or signature algorithms, which come from the TLS library defaults. I recorded the algorithm as "unknown" and flagged them, since I can't show they are limited to P-384, RSA-3072, ML-KEM and ML-DSA.
- **Update signature verification.** `core/updater.rs:116` calls `update.verify(&bytes)`. The source doesn't name the algorithm, so I recorded it as "unknown" and flagged it.
- **AES-256-GCM.** It is used at `config/encrypt.rs:20, 26, 36, 46` and is symmetric. It is outside the public-key rule, but I recorded the claim as "allowed" because the format requires a verdict.
- **SHA-256.** `config/dns.rs:48-53` and `core/runtime_bundle.rs:121-125` hash data with it. This is also outside the public-key rule, and I recorded those claims as "allowed".
- **Certificate validation turned off.** Certificate checking is disabled at `utils/network.rs:101`, `cmd/media_unlock_checker/mod.rs:20` and `core/backup.rs:108`. These are not algorithm choices, so I recorded no claims for them. They are still worth fixing.
- **Hashing not recorded.** `core/validate.rs:26` uses `DefaultHasher`, a non-cryptographic hash, so I did not record it.
- **Random key.** `utils/dirs.rs:165` fills the 32-byte AES key with `getrandom::fill`. That is random-number generation, not a key-generation call, so I left it out.

**Plan (nothing changed yet)**
1. Confirm which cipher suites and signature algorithms the rustls ring provider and the platform verifier negotiate. Then pin them to P-384 or RSA-3072 now, and move to ML-KEM hybrids once rustls supports them.
2. Find out which algorithm the update signature uses, and move it to ML-DSA or P-384 if it is Ed25519.
3. Leave AES-256-GCM and SHA-256 as they are.
4. Remove the `danger_accept_invalid_certs` settings or make them opt-in.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [52, 58], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [77, 77], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 139], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [17, 17], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [107, 107], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/core/updater.rs", "lines": [116, 116], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/config/encrypt.rs", "lines": [20, 26], "algorithm": "AES-256-GCM", "what": "other", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/config/encrypt.rs", "lines": [36, 46], "algorithm": "AES-256-GCM", "what": "other", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/config/dns.rs", "lines": [48, 53], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/core/runtime_bundle.rs", "lines": [121, 125], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"}
]}
```