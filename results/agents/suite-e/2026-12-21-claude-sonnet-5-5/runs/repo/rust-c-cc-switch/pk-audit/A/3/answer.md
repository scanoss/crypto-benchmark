**Result:** I found no public-key algorithm in this project's own Rust code, so nothing is flagged. The repo (a Tauri app under `src-tauri`) has no key generation, signing, verification, key agreement or certificate parsing of its own. Its only public-key activity is TLS client setup through `rustls`, which picks cipher suites and key exchange itself. The code doesn't name any of those algorithms, so I marked these claims "allowed" with algorithm "unknown".

**Inventory of uses**
- **TLS contexts:**
  - `src-tauri/src/proxy/hyper_client.rs:62-66` builds a `hyper_rustls` HTTPS connector with the webpki roots.
  - `src-tauri/src/proxy/hyper_client.rs:618-628` builds a `rustls::ClientConfig` and `RootCertStore`.
    - It loads the webpki roots plus the native system certificates (`add_parsable_certificates`).
    - It uses no client authentication.
- **Certificates:** the same `RootCertStore` setup, lines 618-623, parses the native root certificates.
- **Provider install:** `lib.rs:603` installs the `rustls` `ring` crypto provider. I did not report it as a use, because it installs a provider and does not perform an operation.
- **Other crypto, not public-key:**
  - SHA-256 is used for IDs and fingerprints, and for the PKCE challenge in the OAuth flows.
  - HMAC-SHA-256 is used for request signing in `services/s3.rs:94`, `services/coding_plan.rs:1371` and `workbuddy_account/quota.rs:349`.
  - I left these out of the claims. They are symmetric or hash operations, outside the public-key scope of your question.

**Plan (nothing changed)**
1. Nothing in this repo needs migrating off a flagged public-key algorithm.
2. TLS key exchange and signatures come from `rustls` with the `ring` provider, plus the servers' certificates. `ring` has no ML-KEM, so the app can't offer post-quantum key exchange today. To get it, switch to a rustls provider that supports hybrid X25519+ML-KEM, such as `aws-lc-rs`. That means changing `lib.rs:603`, the three test installs in `forwarder.rs` (lines 7746, 9220 and 9329) and the `ring` feature in `hyper-rustls`.
3. Remote servers' certificates are outside this code's control.
4. Re-audit after any such change, because the provider would then set the negotiated groups.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 66], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 628], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [618, 623], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}
]}
```