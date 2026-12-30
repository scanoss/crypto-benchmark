I found no key generation, signing or certificate parsing in the project's own code. The only public-key uses are TLS client sessions and one update-signature check. Each of these calls leaves the algorithm unspecified, so I report it as "unknown" and mark it "flagged", since I can't show it is P-384, RSA-3072, ML-KEM or ML-DSA.

**Inventory (public-key related)**
- `src-tauri/src/utils/network.rs:52-57` builds a rustls TLS client config with the ring provider and webpki root certificates. The key exchange and signature algorithms are negotiated, not fixed in the call. This is flagged.
- `src-tauri/src/utils/network.rs:78` selects the rustls backend for reqwest, and `:85` installs the preconfigured config. This is also unfixed TLS, so flagged.
- `src-tauri/src/feat/clash.rs:139` creates a `tokio_rustls::TlsConnector` for a TLS handshake. This is flagged.
- `src-tauri/src/core/updater.rs:116` calls `update.verify(&bytes)`, a signature check on the update package. I did not look at which algorithm the updater library uses, so it is "unknown" and flagged.
- `media_unlock_checker/mod.rs:17` and `core/backup.rs:107` open rustls TLS clients and disable certificate verification. These are flagged.

**Not public-key, so not claimed:** I did not claim the symmetric and hash uses, which fall outside the question:
- AES-256-GCM in `config/encrypt.rs`
- SHA-256 in `config/dns.rs` and `core/runtime_bundle.rs`

**Plan (nothing changed)**
1. Find which TLS key-exchange and signature suites the ring provider enables. Move to a provider that offers ML-KEM hybrids, and restrict suites to P-384 and RSA-3072 or larger.
2. Check what key type the updater's signing key uses. Plan to move it to ML-DSA once Tauri supports it.
3. Remove or gate `danger_accept_invalid_certs` and `danger_accept_invalid_hostnames`, since they disable certificate validation.
4. Re-audit after the changes.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [52, 57], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [78, 85], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 139], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/core/updater.rs", "lines": [116, 116], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [17, 21], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [107, 108], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```