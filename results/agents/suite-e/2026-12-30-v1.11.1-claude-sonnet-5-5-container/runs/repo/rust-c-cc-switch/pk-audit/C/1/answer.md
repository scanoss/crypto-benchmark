I found no use of a public-key algorithm that the code names. The inventory has 67 findings, and none of them is a signature, key-exchange or key-generation call. I only skimmed the source with one broad search, which turned up nothing relevant, so this rests mostly on the scanner.

**What the code does with public-key cryptography**
- **TLS client setup:** `src-tauri/src/proxy/hyper_client.rs` uses rustls to open TLS sessions. The `ClientConfig::builder()` call is at line 625, `HttpsConnectorBuilder` at lines 62–63, and the two `TlsConnector.connect` calls at lines 431–432 and 537–538.
- **Root certificates:** the same file loads trust roots at line 62–63 (webpki roots), line 622 (native roots) and line 623 (adding them to the store).
- **Algorithms:** none of these calls fixes a key-exchange or signature algorithm. The handshake negotiates them, so I recorded the algorithm as "unknown".
- **Verdict:** I set every verdict to "allowed", because no specific algorithm outside P-384, RSA-3072, ML-KEM and ML-DSA appears. This is a judgement call, since the negotiated algorithms are unknown.
- **Not claimed:** `rustls::crypto::ring::default_provider().install_default()` appears in `lib.rs:603` and in tests in `forwarder.rs`. It only selects the ring crypto provider, so I did not count it as a use.
- **Reachability:** the scanner marks all of these as unreachable from the application's entry points.
- **Non-public-key crypto:** the scanner also lists SHA-256, HMAC-SHA-256 and random-number generation. These are outside your question, so I left them out.

**Plan (nothing changed yet)**
1. Check which key-exchange groups and signature schemes the ring provider enables by default. The rustls `ClientConfig` builds at `hyper_client.rs:62` and `:625` are the places to look.
2. If the default includes X25519 or ECDSA P-256, which are not on your allowed list, configure a provider that offers P-384 and hybrid ML-KEM groups only. Pin the cipher suites to match.
3. Verify the roots from webpki and the native store. Server certificates signed with RSA-2048 or P-256 will fail a strict policy. Decide whether to allow them for the trust chain.
4. Add a test that inspects the negotiated group and signature scheme.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 432], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 538], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [622, 622], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [623, 623], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}
]}
```