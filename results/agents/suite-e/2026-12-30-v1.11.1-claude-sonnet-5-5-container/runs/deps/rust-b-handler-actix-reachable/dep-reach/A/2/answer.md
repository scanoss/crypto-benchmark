In the sources I could see, the app reaches one cryptographic use in its dependencies, and it never calls any other.

**Reachable:** SHA-256 in `cbench-handler-actix-libb`, `src/lib.rs` line 7 (`Sha256::digest(data)`). The call path is:
- `main` registers the `/fingerprint` route.
- The `fingerprint` handler in `main.rs` calls `cbench_handler_actix_liba::fingerprint`.
- `liba` calls `libb::digest`, which runs the hash.
- Without `serve`, `main` sends itself `GET /fingerprint?data=hello` and prints the result. `run.txt` shows the expected output: `200 2cf24dba…9824`, which is the SHA-256 of "hello".

**Unreachable:** I found no cryptographic uses to list as unreachable. The registry sources for the other crates in `Cargo.lock` aren't on this machine (`~/.cargo/registry/src` is empty, and offline mode is on). That covers `sha2`, `digest`, `block-buffer`, `crypto-common`, `cpufeatures` and the `actix-*` crates. I couldn't open any of them, so I couldn't confirm any call inside them and have not reported any. `sha2` and its helpers do the hashing that `libb` calls, but their internal call sites are not visible to me.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```