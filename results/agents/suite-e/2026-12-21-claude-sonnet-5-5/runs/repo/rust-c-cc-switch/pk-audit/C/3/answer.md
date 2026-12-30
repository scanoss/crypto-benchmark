I found no key exchange or signature calls in the project's own Rust code. The only public-key-related uses are TLS setup and certificate-root loading. None of them fixes a specific algorithm, so I marked them "allowed". Nothing is flagged. I made no changes. This rests on the scanner inventory (56 findings, all in project code). I did not read the source files myself.

**Inventory**
- **Certificates:**
  - `src-tauri/src/proxy/hyper_client.rs` lines 62–63 load the webpki root store through `with_webpki_roots`.
  - `src-tauri/src/proxy/hyper_client.rs` line 622 loads the OS certificates through `load_native_certs`.
- **Protocol (TLS):**
  - `src-tauri/src/lib.rs` line 603 installs the rustls `ring` crypto provider.
  - `src-tauri/src/proxy/forwarder.rs` lines 7746, 9220 and 9329 install the same provider; the call chains show these are in tests.
  - `src-tauri/src/proxy/hyper_client.rs` line 62 builds an `HttpsConnectorBuilder`.
  - `src-tauri/src/proxy/hyper_client.rs` line 625 builds a `rustls::ClientConfig`.
- **Key exchange and signatures:** none found. The rest of the inventory is SHA-256, HMAC-SHA256 and random-number generation, which are not public-key algorithms.
- **Reachability:** the scanner marks all eight TLS and certificate findings as unreachable.

**Flagged:** none. The TLS key exchange and signature algorithms are chosen inside rustls and the `ring` provider, not in this project's code. The negotiated algorithms will include classical ones such as X25519, ECDSA P-256 and RSA, none of which this project selects. That is a configuration risk to check, not a use I saw in the code.

**Plan (nothing changed yet)**
1. Confirm in the source which cipher suites and key-exchange groups the `ClientConfig` at line 625 and the connector at line 62 allow.
2. If the project needs to meet the P-384, RSA-3072, ML-KEM and ML-DSA policy, restrict the rustls provider's key-exchange groups and signature schemes. Prefer a provider that offers ML-KEM hybrids.
3. Re-run the inventory after the change and check the result.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [622, 622], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/lib.rs", "lines": [603, 603], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [7746, 7746], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9220, 9220], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9329, 9329], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 62], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"}
]}
```