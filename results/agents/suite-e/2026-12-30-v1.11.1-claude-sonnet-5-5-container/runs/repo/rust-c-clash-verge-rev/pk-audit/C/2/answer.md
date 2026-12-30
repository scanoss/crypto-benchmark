I inventoried the project's Rust code. It has no explicit key exchange, signature or certificate code, and it uses no public-key algorithm directly. Nothing is flagged on its own terms, but the TLS uses can't be confirmed as allowed. This is an audit only, and I changed no files.

**Public-key and TLS uses**

| Use | Location | Algorithm | Verdict |
|---|---|---|---|
| rustls client config using the `ring` provider, with webpki root certificates, for core downloads | `src-tauri/src/utils/network.rs:54` | unknown | flagged |
| tokio-rustls `TlsConnector.connect` in the delay test | `src-tauri/src/feat/clash.rs:143` | unknown | flagged |

- **Why both are flagged:** the call doesn't fix a key-exchange or signature algorithm. The `ring` provider's defaults negotiate classical ECDHE (X25519 and P-256/P-384) and ECDSA/RSA certificate signatures. X25519, P-256 and RSA below 3072 bits are not on your allowed list. No ML-KEM or ML-DSA is configured. I have no evidence that RSA-3072 or P-384 is the only option. I flagged them as unconfirmed rather than allowed.
- **Certificates:** the code only builds a root-certificate store at `network.rs:56`. It doesn't parse, generate or serialize a certificate.
- **SSH:** `core/runtime_bundle.rs` (around lines 275–326) only copies SSH private-key files for the proxy core. It makes no cryptographic call on them, so it isn't a use.

**Other cryptography, not public-key (all allowed)**

- SHA-256 at `config/dns.rs:48` and `core/runtime_bundle.rs:121`.
- AES-256-GCM at `config/encrypt.rs:20` and `:36`.
- Random-number generation (`getrandom::fill`) at `encrypt.rs:23`, `owner_identity.rs:172`, `service.rs:109`, `dirs.rs:163` and `server.rs:348`.
- The `.mjs` script findings (SHA-256 and `randomUUID`) are out of scope because they aren't Rust.

**Plan (nothing changed yet)**

1. Confirm what the TLS peers actually negotiate. Check which hosts `network.rs` and `clash.rs` connect to and which cipher suites and groups they use.
2. In `network.rs`, replace the `ring` default provider with an explicit provider. Restrict its key-exchange groups to a hybrid or ML-KEM group (for example X25519MLKEM768) or secp384r1, and restrict signature verification to P-384 or RSA-3072 or larger. If a rustls or `aws-lc-rs` version supports ML-KEM, prefer it.
3. Apply the same restricted config to the connector in `clash.rs`.
4. Add tests that assert the negotiated group and signature scheme.
5. Leave SHA-256 and AES-256-GCM as they are.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```