**Findings**

The Rust code has no explicit key exchange, signature or certificate calls. It has two places that open a TLS client session through rustls. The scanner found 18 uses in total. 13 are outside the Rust scope, or are hashes, symmetric ciphers or random-number calls. I left those out.

- `src-tauri/src/utils/network.rs:54-57` builds a rustls `ClientConfig`. It uses the ring crypto provider, the default protocol versions and the webpki root certificates, with no client authentication. This path is reachable.
- `src-tauri/src/feat/clash.rs:143` calls `connector.connect(...)` on a `tokio_rustls::TlsConnector`. The scanner marks this path unreachable.

Neither call picks a key-exchange, signature or certificate algorithm. The ring provider's defaults decide those at handshake time. The defaults include X25519, secp256r1 (P-256), ECDSA and RSA, and none of these is on your allowed list. The source doesn't show which ones get negotiated. I have marked both uses "flagged" because the algorithm is unknown and the defaults aren't restricted to P-384, RSA-3072, ML-KEM or ML-DSA. They are flagged on that basis, not because I saw a specific disallowed algorithm.

Outside the scope of your question, the Rust code also uses AES-256-GCM, SHA-256 and random-number generation. None of these is a public-key algorithm.

**Plan (no changes made yet)**
1. Replace the ring default provider in `network.rs` with a provider whose cipher suites and key-exchange groups you restrict to P-384, plus ML-KEM hybrids once the rustls version supports them. Check that the rustls and provider versions you use offer ML-KEM.
2. Pin the signature-verification algorithms to ECDSA P-384 and RSA with keys of 3072 bits or more. Note that webpki roots and public servers often use P-256 or RSA-2048 certificates. Restricting the algorithms may break downloads, so test that.
3. Make `clash.rs` use the same restricted configuration. The `TLS_CONFIG` it uses isn't shown here, so I need to find where it is defined.
4. Add a test that checks which groups and suites get negotiated.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 57], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```