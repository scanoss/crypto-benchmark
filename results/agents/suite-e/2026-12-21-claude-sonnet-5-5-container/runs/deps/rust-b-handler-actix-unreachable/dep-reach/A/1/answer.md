Only one cryptographic use appears in the dependencies, and the application never reaches it.

- **The use:** `Sha256::digest(data)` at line 4 of `libb/src/lib.rs`, in the dependency `cbench-handler-actix-libb`. It computes SHA-256 through the `sha2` crate.
- **Why it is unreachable:** `libb::digest` is called only from `liba::fingerprint`, which is called only from the `fingerprint` handler in `app/src/main.rs`. That handler is marked `#[allow(dead_code)]` and is never registered. `main` routes only `/health`, so the `/fingerprint?data=hello` request that `main` sends returns 404, and no call path from `main` runs the hash.
- **Not checked:** The registry sources for `sha2` and the actix crates are not available offline, so I could not read inside them. I can therefore report no cryptographic uses inside those crates. `Cargo.lock` lists no TLS, SSH or other crypto crates besides `sha2` and its helpers (`digest`, `crypto-common`, `block-buffer`).

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```