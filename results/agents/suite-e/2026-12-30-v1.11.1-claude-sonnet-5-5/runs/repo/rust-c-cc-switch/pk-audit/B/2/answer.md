**Findings**

The inventory has 67 findings, all in the project's own code. None of them names a public-key algorithm. The rest are SHA-256, HMAC-SHA-256 and CSPRNG calls, which are not public-key uses and so are not claimed.

The public-key-relevant findings are 8 TLS/protocol findings and 3 certificate findings. All 11 are marked unreachable. Most are in `src-tauri/src/proxy/hyper_client.rs`. The rest are `rustls` ring-provider installs in `lib.rs` and `forwarder.rs`. The forwarder ones are in tests.

- **TLS contexts:** The `HttpsConnectorBuilder`, `ClientConfig::builder`, `TlsConnector::connect` and `install_default` calls don't fix a key-exchange or signature algorithm. The algorithm is negotiated at runtime from the rustls ring provider's defaults. I did not see those defaults through a tool. In the ring provider they usually include X25519 and ECDSA P-256, and those would fall outside your allowed set. I could not confirm that here.
- **Certificates:** The calls load the webpki and native root stores. They don't fix a key type. The signature algorithms inside those roots are unknown.

I flagged all 11 because none can be shown to be P-384, RSA-3072, ML-KEM or ML-DSA. The algorithm is "unknown" in every claim. Treat these as "can't verify", not as confirmed violations.

**Plan (nothing changed yet)**

1. Check the Cargo features and `rustls` version to find which cipher suites and key-exchange groups the ring provider enables.
2. Build a custom `CryptoProvider` that restricts key-exchange groups to secp384r1 and, once the dependency supports it, a hybrid or ML-KEM group. Restrict signature verification to P-384 and RSA of at least 3072 bits.
3. Replace `install_default()` in `lib.rs` and the three test sites in `forwarder.rs` with that provider. Pass it to `ClientConfig::builder` in `hyper_client.rs`.
4. Review the root stores loaded by `with_webpki_roots` and `load_native_certs`. Many roots use RSA-2048 or P-256, so decide whether to filter them or accept them for interoperability.
5. Add a test that handshakes with only the allowed groups, then re-run the inventory.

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