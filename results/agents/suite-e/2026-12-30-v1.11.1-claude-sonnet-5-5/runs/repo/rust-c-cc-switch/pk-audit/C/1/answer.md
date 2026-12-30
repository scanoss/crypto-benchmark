I found no public-key algorithm in this repository that I can flag. The scanner reports no key exchange, signature or certificate-parsing call that names an algorithm. Every finding that touches public-key material is a TLS or certificate-store call, and each of those leaves the algorithm open.

**Inventory (67 findings, all in the project's own code)**
- **Hashes and MACs:** 36 SHA-256 and 3 HMAC-SHA-256. These aren't public-key algorithms, so I left them out of the claims.
- **Random number generation:** 17 CSPRNG findings, also left out.
- **TLS and certificate handling (11 findings, all unreachable):**
  - `src-tauri/src/lib.rs:603` installs the rustls `ring` crypto provider. The same call appears in test code in `forwarder.rs` at lines 7746, 9220 and 9329.
  - `src-tauri/src/proxy/hyper_client.rs` builds the TLS connectors and configuration: the hyper-rustls connector with webpki roots (lines 62–63), the tokio-rustls `connect` calls (lines 431–432 and 537–538), and the rustls `ClientConfig::builder` call (line 625).
  - `hyper_client.rs` also loads the native root certificates and adds them to a root store (lines 622–623).

**Flags**
- The call sites don't pick a key-exchange or signature algorithm. The negotiated algorithms (for example ECDHE with X25519, or RSA and ECDSA certificate signatures) are decided by the rustls and `ring` defaults, and I didn't inspect those.
- Because no call names an algorithm, I marked all 11 as "allowed" with algorithm "unknown". That means "not provably non-compliant", not "compliant".
- As far as I can tell, the rustls and `ring` defaults include X25519 and RSA-2048-class certificate chains. If they do, the project would fail your allow-list at the TLS level, and no source line shows it.

**Plan (nothing changed yet)**
1. Pin the TLS provider and its key-exchange groups explicitly. Either build a custom `CryptoProvider` that limits groups to secp384r1 and, once the crypto library supports it, ML-KEM hybrids, or move to a provider that has them.
2. Decide whether outbound TLS to third-party hosts can be restricted at all. Those servers' certificates and signatures are outside this project's control.
3. Re-run the scan after the change and re-assess any finding that then names an algorithm.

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