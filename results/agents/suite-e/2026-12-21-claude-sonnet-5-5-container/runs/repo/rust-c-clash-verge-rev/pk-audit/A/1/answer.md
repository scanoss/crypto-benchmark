The repository has no key exchange, signature or certificate code of its own. Its public-key cryptography comes entirely from TLS clients built on rustls, and I could not tell which public-key algorithms they use. I only grepped for crypto-related terms across the `.rs` files and read the call sites below, so a use my search terms missed would not show up here.

**Inventory**
- **TLS client sessions (rustls with the ring provider, via reqwest or tokio-rustls):**
  - `src-tauri/src/utils/network.rs`: the rustls config is built at lines 54-58 and the reqwest client at lines 77-82.
  - `src-tauri/src/feat/clash.rs`: a `TlsConnector` connects at lines 139-142.
  - `src-tauri/src/cmd/media_unlock_checker/mod.rs`: a reqwest rustls client at lines 16-21.
  - `src-tauri/src/core/backup.rs`: a reqwest rustls client for WebDAV at lines 106-108.
  - None of these calls names a key-exchange or signature algorithm, so the algorithm is "unknown". The negotiated groups and signatures come from the library defaults, which typically include X25519 and ECDSA P-256/RSA. That is why I flagged them.
  - Three of these call `danger_accept_invalid_certs(true)` (`network.rs`, `media_unlock_checker/mod.rs`, `core/backup.rs`). This turns off certificate verification, which is a separate problem from the algorithm choice.
- **No key generation, signing, verification or certificate parsing:** I found none outside the TLS clients above.
- **Non-public-key uses (allowed):**
  - SHA-256 hashing in `config/dns.rs` and `core/runtime_bundle.rs`.
  - AES-256-GCM encryption and decryption in `config/encrypt.rs`.

**Plan (nothing changed yet)**
1. Set the rustls provider's key-exchange groups explicitly to the hybrid or ML-KEM group (for example X25519MLKEM768), or to P-384. Do this in the one config builder in `network.rs`, and use that config in `feat/clash.rs`.
2. Make `core/backup.rs` and `media_unlock_checker/mod.rs` use that same preconfigured TLS config instead of the default `use_rustls_tls()`.
3. Restrict accepted server signature algorithms to P-384 and RSA-3072 or larger, if the provider supports it. ML-DSA certificates are not yet practical on the public web, so expect to depend on what peers offer.
4. Remove or gate the `danger_accept_invalid_certs` and `danger_accept_invalid_hostnames` calls.
5. Leave SHA-256 and AES-256-GCM as they are. They are not public-key algorithms.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 58], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [77, 82], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 142], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [16, 21], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [106, 108], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/core/runtime_bundle.rs", "lines": [121, 125], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/config/dns.rs", "lines": [48, 53], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/config/encrypt.rs", "lines": [20, 27], "algorithm": "AES-256-GCM", "what": "other", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/config/encrypt.rs", "lines": [36, 47], "algorithm": "AES-256-GCM", "what": "other", "verdict": "allowed"}
]}
```