**Audit result.** The project (a Tauri app) has no key exchange, signature or certificate code of its own. It doesn't generate, sign, verify or parse keys. Its public-key cryptography is TLS, which rustls handles with the `ring` provider. The project never names a TLS key-exchange or signature algorithm, so I recorded the algorithm as "unknown". I couldn't tell from the code whether those uses are P-384, RSA-3072 or ML-KEM, so I did not mark any of them "flagged". All three TLS claims are "allowed" (the algorithm isn't fixed), and the SHA-256 and HMAC uses are symmetric.

**TLS uses**
- `proxy/hyper_client.rs:625-627` builds a rustls `ClientConfig` with webpki and native root certificates. This is the only place that builds a rustls TLS context directly.
- `proxy/hyper_client.rs:62-66` builds an HTTPS connector with webpki roots.
- `lib.rs:603` installs the rustls `ring` crypto provider. The same call appears in test code at `forwarder.rs:7746`, `9220` and `9329`, and I did not claim those.
- The many `reqwest::Client` uses are TLS sessions too, but I did not claim each one. They go through the reqwest/rustls stack and name no algorithm.

**Symmetric uses (not public-key)**
- HMAC-SHA-256 at `coding_plan.rs:1371`, `s3.rs:94` and `workbuddy_account/quota.rs:349` (AWS and Volcengine-style request signing).
- SHA-256 hashing in about 50 places, including PKCE challenges, fingerprints and sync manifests. I claimed only the PKCE and HMAC uses below. I did not list the remaining SHA-256 calls individually.

**Plan (nothing changed yet)**
1. Pin the rustls provider and its cipher suites and key-exchange groups explicitly. Choose a provider that offers ML-KEM hybrids (X25519MLKEM768) and P-384 groups.
2. Restrict the TLS signature algorithms to P-384 or RSA-3072 certificates where the server controls them. Public servers will still use whatever they present.
3. Leave SHA-256 and HMAC-SHA-256 alone, since they are symmetric.
4. Add tests that check which key-exchange group each TLS connection negotiates.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 627], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 66], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/lib.rs", "lines": [603, 603], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/services/s3.rs", "lines": [92, 95], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/services/coding_plan.rs", "lines": [1369, 1372], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/services/workbuddy_account/quota.rs", "lines": [347, 350], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/providers/codex_oauth_auth/browser.rs", "lines": [57, 57], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/services/agy_account/oauth.rs", "lines": [80, 80], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/services/dsh_account.rs", "lines": [292, 292], "algorithm": "SHA-256", "what": "hash", "verdict": "allowed"}
]}
```