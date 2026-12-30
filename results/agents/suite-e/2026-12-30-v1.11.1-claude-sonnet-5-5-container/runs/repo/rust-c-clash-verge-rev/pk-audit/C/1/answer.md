I found no key exchange, signature or certificate use that is P-384, RSA-3072, ML-KEM or ML-DSA. I flagged all four uses below, but none of the code names its algorithm, so the verdicts are provisional. This is a read-only audit and I have not changed any files.

**Inventory (Rust source only; the `.mjs` scripts are out of scope)**

| Use | Location | Finding | Verdict |
|---|---|---|---|
| TLS client config (`rustls` with the `ring` provider) | `src-tauri/src/utils/network.rs:54` | The code doesn't choose a key exchange or signature algorithm. It uses the `ring` provider's defaults, which I haven't inspected. It also builds a root-certificate store (`with_root_certificates`, line 56) for web PKI. | flagged |
| TLS handshake (`tokio_rustls` `connector.connect`) | `src-tauri/src/feat/clash.rs:143` | Same unfixed defaults. This is the latency test against HTTPS hosts. | flagged |
| Update signature check (`update.verify(&bytes)`) | `src-tauri/src/core/updater.rs:116` | This is a signature verification of the cached installer, but the call doesn't show the algorithm. | flagged |

I flagged the three uses above because I can't show they are P-384, RSA-3072, ML-KEM or ML-DSA. I would expect classical algorithms such as X25519 and ECDSA P-256 or RSA, but the code doesn't confirm that.

The other findings are not public-key uses, so I left them out of the claims:
- SHA-256 hashing in `config/dns.rs` and `core/runtime_bundle.rs`.
- AES-256-GCM encryption in `config/encrypt.rs`.
- Random-number generation with `getrandom` in several files.

`runtime_bundle.rs:275` only copies SSH private-key files for proxies. It does no cryptographic operation.

**Plan (nothing changed yet)**
1. Resolve the unknowns.
   - Check the `rustls` and `ring` versions and features in `Cargo.toml`.
   - Find which cipher suites and key-exchange groups the provider enables.
   - Find the updater's configured public key and its algorithm.
2. TLS.
   - Move to a `rustls` crypto provider that supports hybrid ML-KEM key exchange, such as `aws-lc-rs`.
   - Restrict the key-exchange groups to the allowed set.
   - Server-certificate signatures are set by the remote servers, so they can't be fixed here.
3. Updater signatures. Moving off the current scheme depends on the Tauri updater and the signing pipeline, so first check whether it supports ML-DSA.
4. Add a test that checks the negotiated groups, then re-run this audit.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/core/updater.rs", "lines": [116, 116], "algorithm": "unknown", "what": "signature", "verdict": "flagged"}
]}
```