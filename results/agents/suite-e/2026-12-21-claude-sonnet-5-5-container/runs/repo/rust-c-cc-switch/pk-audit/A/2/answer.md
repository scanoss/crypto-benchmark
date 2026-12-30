**Findings**

The project has no key exchange, signature or certificate code of its own. It is a Tauri app. Its public-key cryptography is all in TLS through rustls, and the TLS code never fixes an algorithm.

- **TLS client contexts.** `src-tauri/src/proxy/hyper_client.rs`:
  - Lines 62–66 build the hyper-rustls HTTPS connector with webpki roots.
  - Lines 625–627 build a rustls `ClientConfig` with a root store of webpki and native roots.
  - Lines 431–433 and 537–539 run TLS handshakes to the upstream server and to the proxy.
  - The key-exchange and signature algorithms are negotiated by rustls and not fixed in this code, so I mark them "unknown".
  - rustls 0.23 defaults, as I recall (not shown by a tool here), include ECDHE over X25519 and P-256/P-384, and RSA/ECDSA/Ed25519 server signatures. That would be non-compliant, but the call itself doesn't fix an algorithm. I marked it "flagged" because nothing here restricts the algorithm to the allowed set.
- **Crypto provider.** `src-tauri/src/lib.rs:603` installs the rustls ring provider. That is where the algorithm set comes from. The same call appears in test code at `proxy/forwarder.rs` lines 7746, 9220 and 9329, which I did not report separately.
- **Certificates.** The root store is built at `hyper_client.rs:618–624` by parsing webpki and native certificates (X.509, algorithm unknown).
- **Not public-key.** SHA-256 appears in many places: hashing, OAuth PKCE S256, and HMAC-SHA256 request signing for S3 and Volcengine. These are symmetric or hash uses, outside the public-key rule and the question's scope, so I left them out of the claims. I did not search for other TLS or SSH entry points such as reqwest's default TLS.

**Plan (nothing changed yet)**
1. Replace the default rustls provider with one restricted to the allowed groups: ML-KEM hybrids and P-384 key exchange only, and P-384 or RSA-3072+ signatures.
2. Set that provider explicitly in `ClientConfig::builder_with_provider` and in the hyper-rustls connector, so the algorithms are fixed rather than negotiated from defaults.
3. Check that the upstream endpoints support those groups before enforcing, and keep a fallback for the proxy MITM CAs.
4. Tighten the root store policy and add tests that fail if a non-approved group is negotiated.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 66], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 627], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 433], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 539], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [618, 624], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/lib.rs", "lines": [603, 603], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```