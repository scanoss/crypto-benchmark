No. The repository isn't ready for post-quantum cryptography. Every use of quantum-vulnerable public-key cryptography I found is a TLS client context. The project does no signing, key generation or certificate handling of its own.

The TLS uses are all rustls or reqwest-with-rustls client setups. Their key exchange and certificate signatures (ECDHE, RSA/ECDSA) are broken by a quantum computer. The code doesn't pin an algorithm, so I recorded them as "unknown". I didn't open the dependency sources, so I can't say which key-exchange groups or cipher suites are in use.

- **`src-tauri/src/utils/network.rs` 52–60:** builds a rustls `ClientConfig` with the `ring` provider and the webpki root certificates.
- **`src-tauri/src/utils/network.rs` 77–112:** a reqwest client with the rustls backend and an optional preconfigured TLS config. It can also accept invalid certificates and hostnames.
- **`src-tauri/src/feat/clash.rs` 139–143:** a `tokio_rustls` TLS connector handshake. It uses the config from `build_webpki_rooted_tls_config`, built at lines 17–18.
- **`src-tauri/src/cmd/media_unlock_checker/mod.rs` 16–21:** a reqwest client on rustls that accepts invalid certificates and hostnames.
- **`src-tauri/src/core/backup.rs` 106–108:** a reqwest client on rustls for WebDAV backups, which accepts invalid certificates.

The other reqwest HTTPS calls in the media-unlock crate don't open a TLS context themselves. They go through the clients above, so I didn't list them separately.

The only other cryptography I saw is SHA-256 hashing in `config/dns.rs` and `core/runtime_bundle.rs`. It isn't public-key cryptography, so a quantum computer doesn't break it in the same way and I left it out.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 57], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [77, 112], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 143], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/cmd/media_unlock_checker/mod.rs", "lines": [16, 21], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/core/backup.rs", "lines": [106, 108], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```