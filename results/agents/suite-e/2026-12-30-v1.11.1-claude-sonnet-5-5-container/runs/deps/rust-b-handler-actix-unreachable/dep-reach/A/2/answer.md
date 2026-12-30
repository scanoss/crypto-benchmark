The only cryptographic use I found in the dependencies is the SHA-256 call in `libb`, and the application never reaches it.

- **The call:** `cbench-handler-actix-libb` calls `Sha256::digest(data)` at `libb/src/lib.rs` line 4. `cbench-handler-actix-liba` forwards to it from `fingerprint` (`liba/src/lib.rs` line 2).
- **Why it is unreachable:** the application's `fingerprint` handler in `app/src/main.rs` is the only caller of `liba::fingerprint`. It is marked `#[allow(dead_code)]` and is never registered. `main` registers only `/health`. When run without `serve`, the app requests `/fingerprint?data=hello` from itself. That request gets a 404, which matches the `404` in `run.txt`. No call path from `main` reaches the hash.
- **What I did not check:** the dependency sources for the other crates in `Cargo.lock` are not in the local cargo registry, so I could not read them. They include `actix-http` and the `sha2` support crates `digest`, `crypto-common`, `block-buffer` and `cpufeatures`. I report no uses in those crates because I did not see any through a tool.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```