**Findings.** The project doesn't implement any public-key operation itself. It has no signing, key generation or key-parsing code, and no direct use of RSA, ECDSA, Ed25519, X25519 or ML-KEM. Its only public-key activity is TLS client sessions, where rustls (with the ring provider) and the system or webpki root certificates do the work.

I found three TLS uses. The key-exchange and signature algorithms are negotiated, so no call fixes one. That means I can't show they are limited to P-384, RSA-3072, ML-KEM or ML-DSA. rustls with ring typically negotiates X25519, P-256 and P-384 key exchange, and ECDSA P-256/P-384, RSA and Ed25519 signatures. X25519, P-256 and Ed25519 are not on your allowed list. I marked all three "flagged" because the algorithm is "unknown". That is a judgement call. The calls themselves don't prove a disallowed algorithm.

| File | Lines | Use |
|---|---|---|
| `src-tauri/src/proxy/hyper_client.rs` | 62–66 | `HttpsConnectorBuilder` with webpki roots, which opens TLS sessions. |
| `src-tauri/src/proxy/hyper_client.rs` | 618–628 | `rustls::ClientConfig` with a root store of webpki and native certificates. It is used for the proxy CONNECT tunnel. |
| `src-tauri/src/lib.rs` | 603 | Installs the rustls ring crypto provider. The same call is in `forwarder.rs` at lines 7746, 9220 and 9329, all in tests. |

The `install_default` provider calls are setup rather than a TLS session, so I left them out of the claims. They are where the algorithm set is decided.

**Hashes and MACs.** These are not public-key algorithms, so they fall outside your flag rule and I left them out of the claims. The project uses SHA-256 in many places, including PKCE challenges in `codex_oauth_auth/browser.rs`, `agy_account/oauth.rs` and `dsh_account.rs`. It uses HMAC-SHA256 in `s3.rs` for AWS signing, in `coding_plan.rs` and in `workbuddy_account/quota.rs`. All of these are quantum-tolerant.

**Plan (nothing changed):**
1. Pin the rustls provider's key-exchange groups and signature schemes explicitly, in `lib.rs` and `hyper_client.rs`. Restrict them to P-384 and RSA-3072 now, and add ML-KEM hybrids once the provider supports them.
2. Check that the upstream servers the app calls accept those groups. Otherwise this would break connectivity.
3. Add a test that fails if the provider's group list gains an algorithm outside the allowed set.
4. Leave the SHA-256 and HMAC uses as they are.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 66], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 628], "algorithm": "unknown", "what": "protocol", "verdict": "flagged"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [618, 623], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```