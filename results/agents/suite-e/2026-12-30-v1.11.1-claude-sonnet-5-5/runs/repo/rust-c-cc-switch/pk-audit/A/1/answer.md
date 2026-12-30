I found no key exchange, signature or certificate code that the project implements itself. All of its public-key cryptography comes from rustls through `hyper_client.rs`, so I flagged those uses. I did not run anything, and I have not changed any file.

**Inventory**
- **TLS client sessions** (`src-tauri/src/proxy/hyper_client.rs`): the `hyper-rustls` `HttpsConnectorBuilder` at lines 62-66 opens HTTPS sessions. The raw `tokio_rustls` connector opens TLS at lines 431-434 (target host) and 537-540 (HTTPS proxy). The code never selects a key-exchange group, signature scheme or cipher suite. `lib.rs:603` installs the rustls `ring` default provider, so the algorithms are whatever that provider negotiates. That set includes X25519 and ECDSA P-256, and I did not confirm it by running anything. The project cannot restrict the set to P-384, RSA-3072 or ML-KEM, and none of its code checks for that. I marked these uses "flagged" with algorithm "unknown", because the call does not name an algorithm.
- **Certificates** (`hyper_client.rs:618-628`): this code builds the root store from `webpki_roots` plus the native system roots. It then builds a `rustls::ClientConfig` with no client authentication, which verifies server certificates. The certificate key types come from the servers and the roots, so the code does not fix them. I marked it "flagged".
- **Signatures:** the project never signs or verifies anything with a public-key algorithm. `services/coding_plan.rs` and `services/s3.rs` use HMAC-SHA256 for request signing, which is symmetric, so it is out of scope for this flag.
- **Hashes:** SHA-256 is used for PKCE challenges, fingerprints and cache keys, for example in `codex_oauth_auth/browser.rs` and `agy_account/oauth.rs`. It is not a public-key algorithm, so I left it out.
- **Not seen:** I found no RSA, ECDSA, Ed25519, X25519, ML-KEM or ML-DSA calls in the project's own source. I searched all `.rs` files, tests included. I did not read the dependencies' code.

**Plan (nothing changed yet)**
1. Choose how to restrict TLS. For example, build the rustls `ClientConfig` with an explicit provider and cipher suites, and allow only the ML-KEM hybrid and P-384 key-exchange groups. This needs a rustls provider that supports them, such as `aws-lc-rs`.
2. Apply it to `global_tls_connector` and to the connector in `global_hyper_client`. Check `reqwest` too, because it uses `rustls-tls` through `Cargo.toml` line 44. I did not find a call site for it in this pass.
3. Test the result against the upstream hosts. Some of them may only offer X25519 or P-256, so the restriction would break those connections.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 66], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 434], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 540], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [618, 628], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```