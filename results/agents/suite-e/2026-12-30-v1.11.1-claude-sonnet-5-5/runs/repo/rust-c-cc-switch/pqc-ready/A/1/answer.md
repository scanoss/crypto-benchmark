**The repository is not ready for post-quantum cryptography.** It has no post-quantum algorithms. Its only quantum-vulnerable public-key use is TLS, through rustls with the ring provider. I found no direct use of RSA, ECDSA, Ed25519, X25519 or DH. Its other cryptography is SHA-256 and HMAC-SHA256, which a quantum computer does not break in the way it breaks public-key schemes.

I searched only for crypto crates and calls by name. The Bash call I tried to use to read `Cargo.toml` was denied, so I didn't check the dependency list. Other TLS entry points, such as `reqwest` clients, may exist that I didn't see. I did not list `reqwest` clients, because they are not a call I saw in the source.

**Quantum-vulnerable uses:**
- `src-tauri/src/proxy/hyper_client.rs:615-630`: this builds the global rustls `ClientConfig`. It uses the webpki and native root certificates, and the ring default provider. The TLS handshake uses key exchange and certificate signatures that are not post-quantum. The algorithm is not fixed at this call.
- `src-tauri/src/proxy/hyper_client.rs:537-540`: a TLS handshake to an HTTPS proxy.
- `src-tauri/src/proxy/hyper_client.rs:431`: a TLS handshake to the upstream HTTPS server. I did not read past line 431, so this claim covers only that line.
- `src-tauri/src/lib.rs:603`: installs the rustls ring crypto provider as the default. I report it as protocol setup.
- `src-tauri/src/proxy/forwarder.rs:7746`, `9220` and `9329`: the same provider install. These three are in test code.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [618, 628], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [537, 540], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [431, 431], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "src-tauri/src/lib.rs", "lines": [603, 603], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [7746, 7746], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9220, 9220], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"},
{"component": "", "file": "src-tauri/src/proxy/forwarder.rs", "lines": [9329, 9329], "algorithm": "unknown", "what": "protocol", "verdict": "vulnerable"}
]}
```