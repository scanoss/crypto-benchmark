The scan found no direct use of quantum-vulnerable public-key cryptography in the project's Rust code. That is not the same as ready for post-quantum migration, because the TLS use below is quantum-vulnerable and nothing here is post-quantum.

**What I checked**
- The inventory has 67 findings. In the Rust code these are SHA-256 hashes, HMAC-SHA-256 and rustls/TLS setup. The `randomUUID` calls are in TypeScript, which is out of scope.
- A grep of the `.rs` files for RSA, Ed25519, ECDSA, X25519, ECDH, P-256, P-384, secp256, `openssl`, `ssh2` and `jsonwebtoken` returned nothing. The project has no signing, key generation or key agreement code of its own.
- The SHA-256 hashes and HMAC-SHA-256 are symmetric or hash primitives. A quantum computer does not break them in the way it breaks public-key schemes, so I left them out. The hashes are used for PKCE challenges, fingerprints and S3/Volcengine request signing.

**Indirect exposure through TLS**
The project opens TLS sessions through rustls, with the ring crypto provider, and tokio-rustls. A TLS handshake normally uses classical key exchange (ECDHE) and certificate signatures (RSA or ECDSA), and a quantum computer breaks both.

The source never names an algorithm. rustls and its provider choose them, so I report each one as `unknown`. The scanner marks these call sites unreachable from the application's entry points. They are still in the code, so I'm listing them as exposure to check. They are not confirmed algorithm use.

The TLS sites are:
- `src-tauri/src/lib.rs:603`: installs the ring provider.
- `src-tauri/src/proxy/hyper_client.rs:625`: builds the client config.
- `src-tauri/src/proxy/hyper_client.rs:431-432` and `:537-538`: the two TLS connects.
- `src-tauri/src/proxy/hyper_client.rs:62`: the HTTPS connector.
- `src-tauri/src/proxy/forwarder.rs:7746`, `:9220` and `:9329`: provider installs in tests.

I left out the certificate-store calls (`hyper_client.rs:62-63`, `:622`, `:623`). They load trusted roots but don't perform a public-key operation themselves.

**Conclusion**
There is nothing of the project's own to replace. The migration work is in the TLS layer. It needs a rustls/provider version that supports hybrid post-quantum key exchange, such as X25519MLKEM768, and the certificate chains of the servers it talks to remain classical. I did not check dependency versions or lock files, so I can't say whether the current provider supports this.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/lib.rs", "lines": [603, 603], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 625], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 432], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 538], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 62], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [7746, 7746], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9220, 9220], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9329, 9329], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```