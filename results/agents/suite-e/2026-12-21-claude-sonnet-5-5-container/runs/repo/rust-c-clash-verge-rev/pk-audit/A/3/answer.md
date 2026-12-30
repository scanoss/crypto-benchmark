The project's Rust source has no key exchange, signature or certificate code of its own. What it has is TLS client contexts, which fix no public-key algorithm, plus SHA-256 hashing and AES-256-GCM encryption.

**Inventory**
- **TLS (rustls via the `ring` provider, plus reqwest's rustls backend).** These calls leave the key-exchange, signature and certificate algorithms to the rustls defaults. I could not confirm which public-key algorithms get negotiated, and I have not checked the dependency source. The defaults are classical (X25519, ECDSA P-256, RSA) and include no ML-KEM, so I flagged them.
  - `utils/network.rs` 54-57: builds the rustls `ClientConfig` with webpki roots.
  - `utils/network.rs` 77-78: the reqwest client builder, using `tls_backend_rustls`.
  - `feat/clash.rs` 139-143: a `TlsConnector` handshake.
  - `cmd/media_unlock_checker/mod.rs` 17-21: a client that accepts invalid certificates and hostnames.
  - `core/backup.rs` 107-108: a WebDAV client that accepts invalid certificates.
- **SHA-256**, used for file naming and fingerprints. It is not a public-key algorithm, so I marked it allowed.
  - `config/dns.rs` 48-53.
  - `core/runtime_bundle.rs` 121-125.
- **AES-256-GCM**, with a random 32-byte key from `getrandom` stored in `.encryption_key`. It is symmetric, so I marked it allowed.
  - `config/encrypt.rs` 20-27 (encrypt) and 36-47 (decrypt).
- **`DefaultHasher`** in `core/validate.rs` is a non-cryptographic fingerprint, so I did not report it.
- **Updater key.** `tauri.conf.json` holds a minisign public key for the updater. It is a configuration value and not Rust source, so it is out of scope.

**Plan (nothing changed)**
1. Make the TLS provider and its key-exchange groups explicit, and move to a provider with hybrid X25519MLKEM768 once rustls supports it.
2. Remove `danger_accept_invalid_certs` and `danger_accept_invalid_hostnames` where possible. They bypass certificate validation entirely.
3. Keep SHA-256 and AES-256-GCM. They are not quantum-vulnerable at these sizes.
4. Check whether the updater's minisign key (Ed25519) can move to ML-DSA.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 57], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [77, 78], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [17, 21], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [107, 108], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/config/dns.rs", "lines": [48, 53], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/core/runtime_bundle.rs", "lines": [121, 125], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/config/encrypt.rs", "lines": [20, 27], "algorithm": "AES-256-GCM", "what": "other", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/config/encrypt.rs", "lines": [36, 47], "algorithm": "AES-256-GCM", "what": "other", "verdict": "allowed"}
]}
```