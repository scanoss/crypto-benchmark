**Findings**

The inventory has 67 findings, all in the project's own code. It shows no key-exchange or signature calls, no key generation, and no RSA, ECDSA, Ed25519, X25519, ML-KEM or ML-DSA calls. The only public-key-related findings are 11 TLS and certificate calls. The rest are SHA-256, HMAC-SHA-256 and random-number generation, which are not public-key algorithms, so I left them out.

None of the 11 calls fixes an algorithm, so the algorithm is "unknown" for each. The scanner marks all 11 as unreachable. Four are in test code in `forwarder.rs`.

I flagged all 11. None of them can be shown to be P-384, RSA-3072, ML-KEM or ML-DSA. Which key-exchange and signature algorithms get negotiated depends on the rustls provider and on the certificates the server or trust store supplies. The inventory doesn't show either.

- **Provider installs:** `lib.rs:603` and `forwarder.rs:7746`, `9220` and `9329` install the rustls `ring` default provider.
- **TLS setup:** `hyper_client.rs` 62, 431–432, 537–538 and 625 build the HTTPS connector and client config and open TLS connections.
- **Certificates:** `hyper_client.rs` 62–63 loads the bundled webpki root certificates. Lines 622 and 623 load the OS root certificates and add them to the root store.

**Plan (nothing changed yet)**

1. Confirm which cipher suites and key-exchange groups the `ring` provider enables. Check the rustls version and features in `Cargo.toml`. This step is needed because the inventory doesn't show the negotiated algorithms.
2. Restrict the TLS config in `hyper_client.rs` (line 625 and the builder at line 62). Limit the key-exchange groups to P-384 and, once the rustls version supports it, a hybrid or ML-KEM group. Restrict the accepted signature algorithms to RSA-3072 or larger, P-384 and ML-DSA.
3. Review the root stores loaded at `hyper_client.rs` 62–63 and 622–623. They hold roots with other key types, such as P-256 and RSA-2048. Decide whether to restrict them or accept the risk for outbound connections.
4. Replace the four `ring` provider installs with one shared, configured provider. Make the test code use the same one.
5. Re-run the inventory and add tests that assert the negotiated group and signature algorithm.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/lib.rs", "lines": [603, 603], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [7746, 7746], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9220, 9220], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9329, 9329], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 62], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 432], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 538], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [622, 622], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [623, 623], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```