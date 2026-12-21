The only cryptographic use I could see in the dependencies is SHA-256 in the local crate `cbench-handler-actix-libb`, and the application never calls it. The registry sources for the third-party crates (sha2, actix-http and the rest) are not on this machine, so I could not read their code.

**The unreachable use.** `libb/src/lib.rs` line 5 calls `Sha256::digest(data)` inside `digest()`. The chain to it is `liba::fingerprint`, which calls `libb::digest`.

**Why it is unreachable.** The only caller of `liba::fingerprint` is the `fingerprint` handler in `app/src/main.rs`. That handler is marked `#[allow(dead_code)]` and is never registered. The server routes only `/health`, and `main` never calls the handler directly. When run without `serve`, `main` requests `/fingerprint?data=hello` from its own server, which has no such route. So no path from the entry point reaches the hash.

**Other dependencies.** actix-web is built with `default-features = false` and only the `macros` feature, so no TLS is enabled. The lockfile lists no TLS or other cryptographic crates besides sha2. It does list `digest`, `crypto-common` and `block-buffer`, which sha2 uses. Because those sources are missing, I could not check them for calls of their own, and I report none.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```