I found no key exchange, signature or certificate code written in this project. Its only public-key exposure is TLS through rustls, and the source never fixes which algorithms that TLS uses. The scanner reported 19 findings, all in the project's own code. I read the TLS call sites in the source but did not open the other findings.

**Key exchange, signatures, certificates.** The project has no direct calls that generate, parse, sign, verify or agree keys.

**TLS (the only public-key exposure):**
- `src-tauri/src/utils/network.rs:54` builds a rustls `ClientConfig` with the `ring` default provider and the webpki root store. The call names no key-exchange group or signature scheme. The ring provider's defaults (I know these from rustls, not from this repo) include X25519, P-256 and RSA/ECDSA. None of those is P-384, RSA-3072, ML-KEM or ML-DSA. I marked both findings here "flagged" because of that.
- `src-tauri/src/feat/clash.rs:143` runs `TlsConnector.connect` using a shared client config. The algorithm is likewise set only by the provider defaults, so I marked it "flagged".
- `reqwest` with `use_rustls_tls()` also appears in `media_unlock_checker/mod.rs:17` and `core/backup.rs:107`. I did not report these as separate uses, because the scanner raised no finding for them.

**Not public-key and out of the flag list:** AES-256-GCM, SHA-256, and random-number and nonce generation (for example `getrandom::fill` in `config/encrypt.rs:23`). I left these out of the claims.

**Plan (no changes made):**
1. Configure the rustls provider explicitly. Restrict key-exchange groups and signature schemes to what the policy allows. Today P-384 is the only allowed choice rustls offers.
2. Add ML-KEM hybrid key exchange once the rustls provider supports it, for example a provider built on aws-lc-rs.
3. Re-run the inventory to confirm that no flagged algorithms remain.
4. Check that the servers the app contacts still accept the restricted set before releasing.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```