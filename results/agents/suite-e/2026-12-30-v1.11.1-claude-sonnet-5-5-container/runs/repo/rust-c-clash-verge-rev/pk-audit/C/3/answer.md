**Findings.** The Rust code has no explicit public-key operations. It has no RSA, ECDSA, Ed25519, X25519 or DH calls, no certificate parsing or generation, and no signing. The only public-key exposure is two TLS client setups through rustls. The scanner can't tell which key-exchange or signature algorithms they negotiate. That depends on the rustls `ring` provider defaults and on the server. These defaults normally include X25519, secp256r1, ECDSA P-256 and RSA, which are not on your allowed list. I couldn't confirm the negotiated algorithms from the source.

**Inventory** (Rust files only; the `.mjs` scripts are out of scope):
- `src-tauri/src/utils/network.rs:54`: builds a rustls `ClientConfig` with the `ring` provider and webpki root certificates. The key exchange and signature algorithms aren't fixed here, so I marked it flagged.
- `src-tauri/src/feat/clash.rs:143`: a TLS handshake through `TlsConnector.connect`. It uses the shared `TLS_CONFIG` from line 17. The algorithms aren't fixed here either, so I marked it flagged.
- Not public-key, so not claimed: SHA-256 hashing in `dns.rs` and `runtime_bundle.rs`, AES-256-GCM in `encrypt.rs`, and `getrandom` random generation. `runtime_bundle.rs` only copies SSH private-key files for the core and doesn't use them.

**Plan** (nothing has been changed):
1. Pin the rustls provider's `kx_groups` and signature verification algorithms explicitly, and drop the `ring` defaults.
2. Allow only P-384 (secp384r1) and RSA-3072 or larger. Add ML-KEM hybrid groups once the provider supports them, such as `aws-lc-rs` with X25519MLKEM768 or MLKEM768.
3. Check what the servers you connect to support, since P-384-only could break compatibility. These include GitHub downloads and user-configured delay-test hosts.
4. Test the TLS paths in `network.rs` and `clash.rs` after the change.
5. Check the SSH proxy keys in user configs. The mihomo core handles those, not this code.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```