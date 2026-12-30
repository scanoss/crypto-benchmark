I found no public-key key exchange or signature call in the project's Rust code. The inventory lists only TLS setup and certificate-loading calls. None of them names an algorithm, so I flagged all of them, and the plan below includes a step to find out what each one actually uses.

The inventory has 56 findings. The scanner also lists JavaScript and TypeScript files; I left those out because only Rust is in scope. The 31 Rust hash and HMAC-SHA256 uses (SHA-256 and HMAC, which are not public-key) are outside the question, so I did not claim them.

**Public-key-related uses in the Rust code**
- `src-tauri/src/lib.rs:603` installs the rustls `ring` crypto provider as the process default. The provider's cipher suites determine the TLS key exchange and signatures. The call itself fixes no algorithm.
- `src-tauri/src/proxy/forwarder.rs:7746`, `:9220` and `:9329` do the same, inside tests.
- `src-tauri/src/proxy/hyper_client.rs:62-63` builds an HTTPS connector that trusts the bundled `webpki` root certificates.
- `src-tauri/src/proxy/hyper_client.rs:622` loads the operating system's root certificates.
- `src-tauri/src/proxy/hyper_client.rs:625` builds a rustls `ClientConfig`.

**Verdicts.** I did not see a P-384, RSA-3072, ML-KEM or ML-DSA use. I did not open the rustls configuration to see which cipher suites and signature schemes are in effect. The `ring` provider's defaults normally include X25519 and P-256, plus RSA and ECDSA certificates, so these are probably non-compliant. The scanner also marks all of these calls unreachable, so they may be dead code or only reached through paths it did not trace.

**Plan (nothing changed yet)**
1. Open `hyper_client.rs` and the `ClientConfig` builder to confirm which cipher suites, key-exchange groups and signature schemes are enabled.
2. Check whether the rustls version in use can offer ML-KEM hybrid key exchange. If it can, select a provider that supports it, such as `aws-lc-rs`, and restrict the groups to P-384 and ML-KEM.
3. Replace the `ring` provider installs at `lib.rs:603` and in the three tests with that provider.
4. Review the root certificate stores. Public roots are mostly RSA-2048 or P-256, so full compliance may need a pinned or private CA with P-384 or RSA-3072 certificates.
5. Add tests that check which groups and schemes are negotiated.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/lib.rs", "lines": [603, 603], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [7746, 7746], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9220, 9220], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9329, 9329], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [622, 622], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```