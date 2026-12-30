**Findings**

The inventory has 67 findings. None of them is a key exchange, signature or public-key algorithm that the code names. Everything else is SHA-256, HMAC-SHA-256 and CSPRNG calls. Those are not public-key algorithms, so I left them out.

The public-key surface is all TLS through rustls, and the code doesn't fix an algorithm for it:
- **TLS sessions:** `tls_connector.connect` in `src-tauri/src/proxy/hyper_client.rs` at lines 431-432 and 537-538. The handshake picks the key exchange and signature algorithms. The code doesn't choose them.
- **Certificates:** `load_native_certs` at line 622 and `add_parsable_certificates` at line 623 of the same file. They load root certificates and parse them, so their key types depend on whatever is in the system store.
- **Not reported as uses:** the rustls `install_default` calls (`src-tauri/src/lib.rs` line 603 and `src-tauri/src/proxy/forwarder.rs` lines 7746, 9220 and 9329), `ClientConfig::builder`, and the `HttpsConnectorBuilder` calls. They configure TLS and don't perform an operation themselves.
- **Reachability:** the scanner marks all of these as unreachable. That may be because the entry points are dynamic.

**Verdicts**

I can't confirm that any of these uses P-384, RSA-3072, ML-KEM or ML-DSA. The rustls `ring` provider's defaults normally include X25519 and ECDSA P-256, and RSA of unspecified size, but I didn't see that in the scan. I marked all four as "flagged" because they can't be shown to be allowed. The algorithm is "unknown" in each claim.

**Plan (nothing changed yet)**
1. Confirm which cipher suites and key-exchange groups the `ring` provider enables. Check the rustls `ClientConfig` and `Cargo.toml` features, since the scan can't see these.
2. Build the TLS config with an explicit provider and key-exchange groups. Allow only P-384 (secp384r1) now, and add ML-KEM hybrid groups once the rustls version supports them.
3. Limit the accepted signature schemes to ECDSA P-384 and RSA of 3072 bits or more. Plan for ML-DSA when it's available.
4. Review which roots the code trusts. These are `webpki_roots` and the native certificates. Many roots use RSA-2048 or P-256, and you may need to filter or pin them.
5. Add tests that fail if a handshake negotiates a disallowed group.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 432], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 538], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [622, 622], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [623, 623], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```