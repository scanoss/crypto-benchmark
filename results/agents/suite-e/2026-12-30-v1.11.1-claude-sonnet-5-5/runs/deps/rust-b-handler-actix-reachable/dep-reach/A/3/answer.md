The only cryptographic use in the dependencies is one SHA-256 call, and the application reaches it.

**Call path:** `main()` in `app/src/main.rs` registers the `fingerprint` handler on `/fingerprint`. Without the `serve` argument, `main` sends itself a request to `/fingerprint?data=hello`. The handler calls `cbench_handler_actix_liba::fingerprint`. That calls `cbench_handler_actix_libb::digest`, which calls `Sha256::digest` at `libb/src/lib.rs` line 4. The `run.txt` output is `200 2cf24dba…9824`, the SHA-256 of "hello", which fits this path.

**Unreachable:** I found no unreachable cryptographic use. `Cargo.lock` lists no other crypto crate: `sha2`, `digest` and `block-buffer` belong to the SHA-256 path, and `actix-web` is built with `default-features = false`, which leaves out TLS. I could not read the registry sources under `~/.cargo`, because the sandbox blocks that directory. I therefore did not inspect the source of `sha2` or the actix crates, and I report no calls inside them. The `sha2` crate's own internals are not listed as separate uses.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```