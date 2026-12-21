**Findings**

The Rust source has no direct use of key exchange, signatures or certificate handling. The only public-key use is through TLS, where rustls with the `ring` provider picks the algorithms at handshake time. The code does not fix them, so they appear here as "unknown" and I flagged them.

- **`src-tauri/src/utils/network.rs:54`** builds a rustls `ClientConfig` with the ring provider and the webpki root store. It is reachable. The ring provider's default suites use X25519 or P-256 key exchange. Server certificates are usually RSA or ECDSA. None of that is pinned to P-384, RSA-3072, ML-KEM or ML-DSA. **Flagged.**
- **`src-tauri/src/feat/clash.rs:143`** is a `TlsConnector.connect` call that reuses the same config. The scanner marks it unreachable. It is the same TLS use, so **flagged**.
- **`src-tauri/src/core/backup.rs:107`** and **`src-tauri/src/cmd/media_unlock_checker/mod.rs:17`** call `use_rustls_tls()` on a reqwest client. This is the same kind of TLS use. The scanner did not list them, but I saw them in a grep. **Flagged.**

**Allowed**

- **Symmetric and hash uses:** AES-256-GCM in `config/encrypt.rs` (lines 20 and 36), SHA-256 in `config/dns.rs:48` and `core/runtime_bundle.rs:121`, and getrandom random-number calls. None of these is a public-key algorithm, so none is flagged. I left them out of the claims because they are not key exchange, signatures or certificates.
- **JavaScript files:** the `.mjs` files are out of scope.

**Plan (nothing changed yet)**

1. Decide the target TLS policy. For P-384 and RSA-3072, restrict the rustls provider's key-exchange groups and signature algorithms to P-384 (secp384r1). For ML-KEM, use a provider that offers hybrid X25519MLKEM768. Note that hybrid groups still contain X25519, so it would stay flagged under a strict reading.
2. Replace `ring::default_provider()` in `network.rs` with a customized provider. Examples are `aws-lc-rs` with its post-quantum key-exchange groups, or a ring provider whose `kx_groups` is filtered.
3. Route the `use_rustls_tls()` clients in `backup.rs` and `media_unlock_checker` through the same shared config.
4. Server certificates are out of our control, because they come from public CAs. Restricting signature algorithms may break connections, so test against the real endpoints. For the Clash controller connection, consider pinning.
5. Add a test that asserts the negotiated group and cipher suite.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 56], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [107, 107], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [17, 17], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```