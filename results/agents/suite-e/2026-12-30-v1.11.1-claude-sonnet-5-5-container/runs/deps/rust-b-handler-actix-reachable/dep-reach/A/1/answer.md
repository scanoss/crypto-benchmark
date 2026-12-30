The application reaches one cryptographic use in its dependencies, and it never calls any other.

- **Reachable:** `libb/src/lib.rs`, line 4, calls `Sha256::digest(data)`. The call path from the entry point is:
  - `main` registers the `/fingerprint` route.
  - The route's handler is `fingerprint` in `app/src/main.rs`.
  - That handler calls `cbench_handler_actix_liba::fingerprint`.
  - That function calls `cbench_handler_actix_libb::digest`, which runs the SHA-256 hash.
  - The default run (no `serve` argument) sends a request to `/fingerprint?data=hello`, so the path runs every time. `run.txt` records a 200 response with the SHA-256 of "hello".
- **Not checked:** I found no registry sources in this environment. That includes `sha2` 0.10.8, the crate `libb` uses, and the other 100-odd crates in `Cargo.lock`. I therefore couldn't search them for cryptographic calls.
- **Why I expect nothing else:** `actix-web` is built with `default-features = false` and only `macros`. The lockfile has no TLS, SSH, signature or key-exchange crate. The only crypto-related crates in it are the SHA-256 stack: `sha2`, `digest`, `block-buffer`, `crypto-common`, `generic-array`, `cpufeatures`. These contain the hashing internals that `libb`'s call uses.
- **Unreachable:** I found nothing to report.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```