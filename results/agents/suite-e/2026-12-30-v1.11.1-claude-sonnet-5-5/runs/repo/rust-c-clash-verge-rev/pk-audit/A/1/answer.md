I found no key-exchange, signature or certificate algorithm that the code names itself. Each public-key use sits behind a library call that doesn't fix an algorithm, so I recorded those as "unknown". I flagged them because I can't show they are P-384, RSA-3072, ML-KEM or ML-DSA. This was a read-only search of the project's `.rs` files, so I haven't changed anything.

**Public-key uses (all flagged)**
- `src-tauri/src/utils/network.rs:54-57` builds a rustls TLS client config. It uses the ring crypto provider, the webpki root certificates and the safe default protocol versions. The code doesn't pin a key-exchange or signature algorithm, so the negotiated algorithms are unknown.
- `src-tauri/src/utils/network.rs:78` sets up a reqwest client with the rustls backend (`tls_backend_rustls`). It is also a TLS session with no pinned algorithm.
- `src-tauri/src/feat/clash.rs:139` creates a `tokio_rustls::TlsConnector` and opens a TLS handshake. It uses the config built in `network.rs`.
- `src-tauri/src/cmd/media_unlock_checker/mod.rs:17` and `src-tauri/src/core/backup.rs:107` build reqwest clients with `use_rustls_tls()`, which opens TLS contexts. Both also call `danger_accept_invalid_certs(true)`, which turns off certificate validation.
- `src-tauri/src/core/updater.rs:116` calls `update.verify(&bytes)`, a signature check on the downloaded update. The call doesn't name the algorithm, and I didn't look at the updater's configuration, so it is "unknown".

**Symmetric and hash uses**
These aren't public-key algorithms, so I'm only listing them. They don't get claims, because the verdict only applies to public-key algorithms.
- AES-256-GCM encryption and decryption in `src-tauri/src/config/encrypt.rs`, at lines 20-26 and 36-46.
- SHA-256 hashing in `src-tauri/src/config/dns.rs:48-53` and `src-tauri/src/core/runtime_bundle.rs:121-125`.

**Plan before any change**
1. Check which key-exchange groups and signature schemes the rustls ring provider negotiates in the TLS code. Then decide whether to restrict them or switch to a provider with ML-KEM hybrid groups.
2. Read the Tauri updater configuration to find which signature algorithm it uses. Then decide whether a post-quantum signature is feasible.
3. Review the two `danger_accept_invalid_certs(true)` sites, which are a security issue regardless of algorithm.
4. Re-run the audit after each change.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 57], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [78, 78], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 139], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [17, 17], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [107, 107], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/core/updater.rs", "lines": [116, 116], "algorithm": "unknown", "what": "signature", "verdict": "flagged"}
]}
```