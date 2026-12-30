**Short answer: no. The repository isn't ready for post-quantum cryptography.** The only public-key cryptography I found is TLS, and it uses classical key exchange and certificate signatures, which a quantum computer breaks. I found no post-quantum configuration.

**What I checked**
- The inventory has 19 findings, all in the project's own code. Of these, 15 are algorithms: SHA-256, AES-256-GCM and random-number generation. Those are symmetric or hash primitives, so I did not count them as broken. Three are TLS protocol findings and one is related crypto material.
- A source search for RSA, ECDSA, Ed25519, X25519, ECDH, x509, ssh and similar names found no direct use of them.

**Quantum-vulnerable uses**
- `src-tauri/src/utils/network.rs:54-57` builds the rustls `ClientConfig` with the `ring` provider and the webpki root certificates. The code doesn't set a key-exchange group or signature scheme. It takes rustls's defaults, which are classical: ECDHE (X25519 or P-256) for key exchange, and RSA or ECDSA certificate signatures. I read this from the code and did not run it. Nothing in the code selects a post-quantum or hybrid key-exchange group.
- `src-tauri/src/feat/clash.rs:17-18` builds the static `TLS_CONFIG` from that same config.
- `src-tauri/src/feat/clash.rs:139-143` opens a TLS session to a proxy with `TlsConnector::connect`. This is a classical key exchange and certificate check.

**Other TLS use I did not list**
- The media-unlock checker and the backup code build clients that skip certificate checks. These are in `src-tauri/src/cmd/media_unlock_checker/mod.rs:20-21` and `src-tauri/src/core/backup.rs:108`. I did not read them, so I did not list them as claims. They probably use reqwest's default TLS settings, which are also classical.
- Separately, they turn off certificate validation. That is a security weakness today, whatever happens with post-quantum migration.

**What migrating would involve**
- The migration is mostly a configuration and dependency change. Switch the rustls provider to one that offers hybrid X25519MLKEM768 key exchange, and keep the reqwest clients on the same TLS stack.
- Certificate signatures depend on the servers' certificates, which this code doesn't control.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/utils/network.rs", "lines": [54, 57], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [17, 18], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/feat/clash.rs", "lines": [139, 143], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```