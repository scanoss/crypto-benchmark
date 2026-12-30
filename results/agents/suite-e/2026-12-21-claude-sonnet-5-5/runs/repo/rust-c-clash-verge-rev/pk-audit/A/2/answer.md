**Inventory.** The project's own code does not generate keys, sign, verify, parse certificates or run a key exchange itself. It only opens TLS contexts through rustls, directly or through reqwest. A TLS context does not fix a key-exchange or signature algorithm at the call, so I recorded the algorithm as "unknown". I marked these claims "allowed" because I saw no concrete non-allowed public-key algorithm. I marked the rustls provider config as "flagged" because it uses the `ring` provider. That provider's default key-exchange and signature suites are not limited to P-384, RSA-3072, ML-KEM and ML-DSA. I did not confirm that from the provider's code.

Uses seen:
- `src-tauri/src/utils/network.rs:54-57`: builds a rustls `ClientConfig` with the `ring` provider and the webpki root store.
- `src-tauri/src/utils/network.rs:77-79`: opens a reqwest client on the rustls TLS backend.
- `src-tauri/src/feat/clash.rs:139-143`: runs a TLS handshake with `TlsConnector`.
- `src-tauri/src/cmd/media_unlock_checker/mod.rs:17`: opens a reqwest client on rustls. The same client accepts invalid certificates and hostnames, which is a certificate-validation weakness.
- `src-tauri/src/core/backup.rs:107`: opens a reqwest client on rustls. It also accepts invalid certificates.

Symmetric and hash uses are not public-key algorithms. I listed them for completeness and marked them "allowed":
- `src-tauri/src/config/encrypt.rs:20` and `:36`: AES-256-GCM.
- `src-tauri/src/config/dns.rs:48` and `src-tauri/src/core/runtime_bundle.rs:121`: SHA-256.

I did not read every file in the repository. The `Bash` tool was denied, so I could not run extra checks. The searches covered the whole project, but I only read the surrounding lines for the network and clash files. For the media-unlock and backup files I relied on the search hits alone.

**Plan (nothing changed yet):**
1. Pin the rustls provider's key-exchange and signature suites. Restrict them to P-384, RSA-3072 and, once available, ML-KEM and ML-DSA hybrids.
2. Remove the `danger_accept_invalid_certs` and `danger_accept_invalid_hostnames` paths, or gate them behind an explicit user opt-in with a warning.
3. Check the dependencies' TLS and SSH code, which was out of scope here.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 57], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [77, 79], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 143], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [17, 17], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [107, 107], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/config/encrypt.rs", "lines": [20, 20], "algorithm": "AES-256-GCM", "what": "other", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/config/encrypt.rs", "lines": [36, 36], "algorithm": "AES-256-GCM", "what": "other", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/config/dns.rs", "lines": [48, 48], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/core/runtime_bundle.rs", "lines": [121, 121], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"}
]}
```