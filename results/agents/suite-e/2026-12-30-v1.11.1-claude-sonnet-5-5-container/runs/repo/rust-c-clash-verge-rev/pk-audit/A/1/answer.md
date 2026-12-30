I found no public-key algorithm that is visibly outside the allowed set. I also found no key-exchange, signature or certificate call that names its algorithm. This was a read-only audit and I changed nothing. I grepped the `.rs` files for crypto terms and then read the matching call sites.

**Inventory of public-key uses**
- **TLS client config** (`src-tauri/src/utils/network.rs:54-58`): this builds a rustls `ClientConfig` with the `ring` provider, the default protocol versions and the webpki root certificates. The call doesn't fix a key-exchange or signature algorithm, so I recorded it as "unknown" and "allowed".
- **reqwest with rustls**: `network.rs:78` and `network.rs:85` use the rustls backend, and `media_unlock_checker/mod.rs:17` does the same. These are also "unknown" and "allowed".
- **TLS handshake timing** (`feat/clash.rs:139-143`): this opens a rustls connection to a host. It is "unknown" and "allowed".
- **Backup client** (`core/backup.rs:107-108`): this is another rustls client, and it sets `danger_accept_invalid_certs(true)`. The algorithm is "unknown". That setting turns off certificate validation, so I'd treat it as a finding even though it isn't an algorithm problem.
- **Update verification** (`core/updater.rs:116`): `update.verify(&bytes)` checks a signature. The algorithm is not visible here, so I recorded it as "unknown". I marked it "flagged" so that someone confirms what the updater uses. Tauri's updater normally uses Ed25519 (minisign), which would not be allowed, but I did not see that in this repo.

I left out symmetric and hash uses because they aren't public-key algorithms. These are AES-256-GCM in `config/encrypt.rs` and SHA-256 in `config/dns.rs:48` and `core/runtime_bundle.rs:121`.

The SSH hits in `runtime_bundle.rs` only copy private-key files for mihomo. They don't perform a cryptographic operation.

**Plan (nothing changed yet)**
1. Confirm which signature algorithm the updater verifies against. Look at the updater public key in the Tauri config and at the `tauri-plugin-updater` dependency.
2. Check which key-exchange groups and signature schemes the rustls `ring` provider enables. Then decide whether to restrict them or switch to a provider with ML-KEM hybrids.
3. Remove `danger_accept_invalid_certs(true)` from the backup client, or limit it to an explicit user opt-in.
4. Re-run this audit after those changes.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 58], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [78, 78], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 143], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [17, 17], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [107, 108], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/core/updater.rs", "lines": [116, 116], "algorithm": "unknown", "what": "signature", "verdict": "flagged"}
]}
```