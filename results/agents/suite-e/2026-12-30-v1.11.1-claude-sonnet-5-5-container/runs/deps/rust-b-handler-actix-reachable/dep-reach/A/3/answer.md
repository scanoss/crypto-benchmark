Only one cryptographic use in the dependencies is visible to me, and the app reaches it from its entry point.

- **Call path:** `main` registers `fingerprint` as the `/fingerprint` route. `fingerprint` calls `cbench_handler_actix_liba::fingerprint`. That calls `cbench_handler_actix_libb::digest`, which runs `Sha256::digest(data)` at `libb/src/lib.rs` line 5. The no-argument run takes this path too, because it requests `/fingerprint?data=hello`. `run.txt` holds `2cf24dba…`, which is the SHA-256 of "hello".
- **Not checked:** The registry sources for `sha2` and `actix-web` are not on this machine, and I did no network access. I could only read the path crates `liba` and `libb`. So I could not check the registry crates for cryptographic calls, and I list no claims for them.
- **Likely none in actix-web:** `actix-web` is built with `default-features = false`, and the lockfile has no TLS or other crypto crate besides `sha2` and its helpers `digest`, `block-buffer` and `crypto-common`. I expect nothing there, but I did not see the source.
- **`liba`:** It makes no cryptographic call of its own. It only forwards to `libb`.
- **Unreachable:** I found no cryptographic use that the app never calls.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```