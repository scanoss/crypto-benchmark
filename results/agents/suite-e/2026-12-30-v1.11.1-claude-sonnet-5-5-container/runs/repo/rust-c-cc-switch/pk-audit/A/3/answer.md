I found no project-owned key exchange, signature or certificate code. The only public-key cryptography is TLS, and it comes from dependencies (`rustls` with the `ring` provider, and `webpki-roots`). The project never names a curve or an RSA size.

**Inventory**
- **TLS provider:** `src-tauri/src/lib.rs:603` installs the `rustls` `ring` crypto provider as the process default. The same call appears in test code in `proxy/forwarder.rs` (lines 7746, 9220 and 9329). I did not list those separately.
- **TLS client with certificates:** `proxy/hyper_client.rs:618-628` builds a `rustls::ClientConfig`. Its root store holds the `webpki-roots` roots plus the system's native certificates. It loads those certificates with `add_parsable_certificates` and uses no client authentication.
- **HTTPS connector:** `proxy/hyper_client.rs:62-66` builds a `hyper_rustls` HTTPS connector. It uses the `webpki-roots` roots and HTTP/1.
- **Other HTTPS clients:** the `reqwest` clients (rustls-tls) in `http_client.rs`, `icon_fetch.rs`, `login.rs` and others also use TLS. I did not claim them individually.
- **Not public-key:** SHA-256 and HMAC-SHA256 are used for content hashes, PKCE challenges and S3 / Volcengine request signing. They are not public-key algorithms, so I left them out of the claims.

**Flagging.** The negotiated key exchange and signature algorithms are chosen by the `rustls` and `ring` defaults. Those defaults include X25519, P-256 and ECDSA/RSA signatures, none of which is on the allowed list. I marked the TLS uses "flagged" for that reason. This is inferred from the dependency's defaults. The project code does not name any algorithm.

**Plan (no changes made)**
1. Pin the `rustls` key-exchange groups to a post-quantum hybrid (ML-KEM) when a PQ provider is available. Use P-384 as the fallback, with a custom `CryptoProvider`.
2. Restrict signature verification to P-384 and RSA-3072 or larger. Check this against what the target servers actually offer, since most public servers use P-256 or RSA-2048 certificates.
3. Apply the same configuration to `reqwest` and `hyper_rustls`, so every client uses one shared provider.
4. Add a test that checks the negotiated group.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/lib.rs", "lines": [603, 603], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [618, 628], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 66], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"}
]}
```