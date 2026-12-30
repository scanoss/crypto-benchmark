The application's dependencies contain one cryptographic use, and the application never reaches it.

- **The use:** `libb/src/lib.rs` line 5 calls `Sha256::digest(data)` inside `digest()`. `liba::fingerprint` calls it, so the chain from `liba` to `libb` is real.
- **Why it's unreachable:** `main` only registers `/health`, and the `/fingerprint` route is never added to the `App`. The only caller of `liba::fingerprint` is the handler `fingerprint()` in `app/src/main.rs`. It is marked `#[allow(dead_code)]` and nothing calls it. The "without serve" path requests `/fingerprint?data=hello`, but that request gets a 404 because no handler exists for it. So no path from `main` reaches the SHA-256 call.
- **Other dependencies:** I did not find any other cryptographic crates in `Cargo.lock`. It lists only `sha2`, `digest` and `crypto-common`, and the `actix-web` dependency is declared with `default-features = false`. The crates.io sources aren't available offline, so I couldn't read the code inside `sha2` or the actix crates. That means I didn't check for hashing inside those registry crates. I report only the use I saw in source.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```