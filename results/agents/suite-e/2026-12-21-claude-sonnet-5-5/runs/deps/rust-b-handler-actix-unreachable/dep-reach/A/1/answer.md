The only cryptographic use in the dependencies is a SHA-256 hash, and the application never reaches it.

- **The use:** `libb/src/lib.rs` line 4 calls `Sha256::digest(data)`. The call chain to it is `libb::digest`, called from `liba::fingerprint`, called from the app's `fingerprint` handler.
- **Why it is unreachable:** `main` registers only `/health` on the `App`. The `fingerprint` handler is marked `#[allow(dead_code)]` and never routed. Nothing else in `main` calls `liba` or `libb`. `run.txt` shows `404` for the `/fingerprint` request, which fits this.
- **Other dependencies:** I found no other crypto uses. `Cargo.lock` lists no TLS, SSH or RSA/EC crate, and no `sha1`. `actix-web` is pulled in with `default-features = false`, so its TLS and websocket features are off. The vendored sources of the actix crates aren't on disk here (the shell was denied), so that rests on the lockfile and the feature flags, not on reading their code.
- **Inside `sha2`:** I did not read the internals of `sha2` and its helper crates (`digest`, `block-buffer`, `cpufeatures` and so on). The one call into them from application-facing code is the `libb` line above.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```