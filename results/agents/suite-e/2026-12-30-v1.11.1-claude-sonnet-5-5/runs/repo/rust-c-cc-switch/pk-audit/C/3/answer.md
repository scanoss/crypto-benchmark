**Findings:** I found no public-key algorithm that the code fixes. The inventory has no signature, key-generation or explicit key-exchange calls. Its 67 findings are mostly SHA-256, HMAC-SHA-256 and random-number calls. Those aren't public-key algorithms, so I left them out.

The public-key surface is all TLS through rustls, and it all sits in `src-tauri/src/lib.rs`, `proxy/hyper_client.rs` and `proxy/forwarder.rs`:
- **Provider setup:** the rustls `ring` provider is installed at `lib.rs:603` and in three tests in `forwarder.rs`.
- **TLS clients:** `hyper_client.rs` builds an HTTPS connector (lines 62–63), runs two TLS connects (lines 431–432 and 537–538) and builds a `ClientConfig` (line 625).
- **Certificates:** the connector loads webpki root certificates (lines 62–63). Lines 622–623 load the OS root certificates and add them to the root store.

None of these calls picks a key-exchange, signature or certificate-key algorithm. The cipher suites, key exchange and certificate key types come from the rustls and `ring` defaults and from the servers' certificates, and I didn't inspect either. I therefore set the algorithm to "unknown" and the verdict to "allowed", because nothing visible is a disallowed algorithm.

The inventory marks all of these as unreachable, so they may not run.

**Plan (nothing changed yet):**
1. Check which TLS cipher suites and key exchanges the rustls and `ring` defaults offer. The defaults include X25519 and ECDSA P-256, which the policy would flag.
2. Decide whether the project needs to pin a provider or key-exchange groups. Today it uses the plain defaults, so there is nothing to replace in the project's code.
3. For ML-KEM hybrid key exchange, move to a rustls provider that supports it. Do this once rustls and its provider support it, and test it against the target servers.
4. Re-run the inventory afterwards to confirm no flagged algorithm is configured.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/lib.rs", "lines": [603, 603], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [7746, 7746], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9220, 9220], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9329, 9329], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 62], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 432], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 538], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [622, 622], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [623, 623], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"}
]}
```