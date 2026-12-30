No. The inventory shows no post-quantum protection, and the only public-key use it found is TLS.

The inventory has 19 findings. The rest are SHA-256, AES-256-GCM and random number generation. A quantum computer doesn't break those at their usual sizes. I didn't open the source files, so this rests on the inventory's matches and call chains alone.

Two TLS uses are quantum-vulnerable:

- **`src-tauri/src/feat/clash.rs:143`**: `tokio_rustls::TlsConnector.connect` opens a TLS client session. The handshake uses an elliptic-curve key exchange (ECDHE or X25519). The server certificate is checked with RSA or ECDSA signatures. A quantum computer breaks both.
- **`src-tauri/src/utils/network.rs:54`**: `rustls::ClientConfig::builder_with_provider` is set up with the `ring` default provider. It is used for package downloads. This is the same classical key exchange and certificate verification. The `ring` provider doesn't offer post-quantum key exchange, such as hybrid ML-KEM.

I'm reporting the algorithm as ECDH because the inventory doesn't name the exact TLS key exchange. The project makes no key-generation, signing or encryption calls of its own. Its exposure comes only from these two TLS configurations.

To migrate, use a rustls provider that supports hybrid post-quantum key exchange, such as X25519MLKEM768. Certificate signatures need a separate plan. They depend on what the servers present.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [143, 143], "algorithm": "ECDH", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 54], "algorithm": "ECDH", "what": "protocol", "verdict": ""}
]}
```