I found no use of a public-key primitive that the code fixes to a specific algorithm. The project is a Tauri app in `src-tauri`. The only public-key activity is TLS client sessions through rustls with the `ring` provider. The code doesn't pick the key-exchange, signature or certificate algorithm in those calls. The negotiated algorithms (for example X25519 and ECDSA or RSA certificates) come from the library defaults and the servers' certificates. I marked those claims "unknown" with verdict "flagged", because the code doesn't show them to be P-384, RSA-3072, ML-KEM or ML-DSA. Nothing was changed.

**Inventory**
- **Certificates:**
  - `proxy/hyper_client.rs:618-624` builds a root store from webpki roots and native system certificates.
  - `proxy/hyper_client.rs:625-628` builds a rustls `ClientConfig` and `TlsConnector`.
- **TLS context:** `proxy/hyper_client.rs:62-66` builds the `hyper_rustls` HTTPS connector with webpki roots. The reqwest client uses `rustls-tls`, but I did not look at where it is built.
- **Not used:** I found no signing, verification, key generation, key agreement or key-parsing calls in the project's own code.
- **Out of scope for the claims:**
  - SHA-256 is used for hashing, PKCE S256 challenges and digests, and HMAC-SHA256 for request signing in `services/s3.rs`, `services/coding_plan.rs` and `workbuddy_account/quota.rs`.
  - These are not public-key algorithms, so I didn't claim them.
  - The `rustls::crypto::ring::default_provider().install_default()` calls in `lib.rs` and the forwarder tests only select a provider.

**Plan** (not carried out)
1. Confirm which rustls cipher suites and key-exchange groups are actually negotiated. Check the `Cargo.lock` versions and the reqwest TLS configuration.
2. Replace the `ring` provider with one that offers ML-KEM hybrid key exchange (for example `aws-lc-rs`), and restrict the groups on the `ClientConfig` at `hyper_client.rs:625`.
3. Accept that server certificate algorithms (ECDSA P-256 and RSA) are set by remote servers. The only available control is to track ML-DSA certificate support in webpki.
4. Add a test that asserts the negotiated group.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [618, 624], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 628], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 66], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```