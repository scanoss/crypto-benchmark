I found no explicit key exchange or signature calls in this project. The inventory has 56 findings. None of them is a public-key operation with a fixed algorithm. The only public-key-related uses are 2 certificate loads and 6 TLS or protocol setups through rustls, with the algorithm left to the library. I did not open the source files. Everything below comes from the scanner inventory.

**Inventory**
- **Key exchange:** none called directly. The TLS handshake algorithms are chosen inside rustls, using the `ring` provider, so the code doesn't fix them.
- **Signatures:** none called directly.
- **Certificates:**
  - `hyper_client.rs:62-63` loads the webpki root store.
  - `hyper_client.rs:622` loads the native root certificates.
- **TLS and protocol:**
  - `lib.rs:603` installs the ring crypto provider.
  - `forwarder.rs` has three more provider installs, at lines 7746, 9220 and 9329. All three are in tests.
  - `hyper_client.rs:62` builds an HTTPS connector.
  - `hyper_client.rs:625` builds a rustls client config.
- **Other findings:** the remaining findings are SHA-256, HMAC-SHA256 and CSPRNG calls. They aren't public-key algorithms, so I left them out.

**Flags**
The algorithm is not fixed in any of these uses, so I can't show that any of them is outside the allowed set of P-384, RSA-3072, ML-KEM and ML-DSA. I marked all eight "flagged", because the algorithm in use is unknown and not shown to be allowed. In practice the rustls ring default suites negotiate X25519, P-256 and P-384 key exchange and ECDSA, RSA and Ed25519 signatures. Server and root certificates will mostly use P-256 or RSA-2048. That would need confirming. All eight findings are marked unreachable by the scanner, so the live risk is lower than it looks.

**Plan (nothing changed yet)**
1. Confirm which TLS suites and groups rustls actually negotiates. Check the rustls version and features in `Cargo.toml`.
2. Decide the target configuration. For example, use a custom crypto provider that restricts key exchange to P-384 or to hybrid ML-KEM, and restricts signatures to P-384 or RSA-3072.
3. Apply that provider in one place, `lib.rs:603`. Update the `hyper_client.rs` config to use it. Align the test installs in `forwarder.rs` with it.
4. Check the upstream servers' certificate chains against the allowed set. Note that the webpki and native roots include P-256 and RSA-2048 roots.
5. Add a test that checks the negotiated group and signature algorithm.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [622, 622], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/lib.rs", "lines": [603, 603], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [7746, 7746], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9220, 9220], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9329, 9329], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 62], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```