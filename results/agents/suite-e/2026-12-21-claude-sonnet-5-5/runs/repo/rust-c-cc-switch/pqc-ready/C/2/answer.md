**The repository is not ready for post-quantum cryptography, but it has no direct public-key code of its own.** The inventory has 56 findings. None is a signature, key-exchange, public-key encryption or key-generation call. The rest are SHA-256 hashes, HMAC-SHA256 and random-number generation. A quantum computer doesn't break these in the way it breaks public-key schemes.

The exposure is in TLS. The project builds TLS clients with `rustls` and `hyper-rustls`. Those handshakes use classical key exchange and certificate signatures, such as X25519, ECDHE and RSA or ECDSA certificates. A quantum computer breaks all of these. The code never names the algorithms, so I report them as "unknown". Nothing in the project's code selects a post-quantum or hybrid key exchange.

TLS contexts opened in the project's code:
- `src-tauri/src/proxy/hyper_client.rs` lines 62–63 build an HTTPS connector with the `webpki` root certificates.
- `src-tauri/src/proxy/hyper_client.rs` lines 625–627 create a `rustls::ClientConfig`.

The scanner marks both as unreachable from the application's entry points.

Not counted as uses:
- Four calls to `rustls::crypto::ring::default_provider().install_default()` only install the crypto provider. They are at `lib.rs` line 603 and `forwarder.rs` lines 7746, 9220 and 9329.
- `hyper_client.rs` line 622 loads the native root certificates. That is not an operation on a key.

I took the scanner's reachability flags and the call details as given. I didn't open the source files myself.

```json
{"claims": [
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [62, 63], "algorithm": "unknown", "what": "protocol", "verdict": ""},
{"component": "", "file": "src-tauri/src/proxy/hyper_client.rs", "lines": [625, 627], "algorithm": "unknown", "what": "protocol", "verdict": ""}
]}
```