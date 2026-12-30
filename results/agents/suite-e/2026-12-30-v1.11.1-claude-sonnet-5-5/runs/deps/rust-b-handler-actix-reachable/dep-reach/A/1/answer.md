I found one cryptographic use in the dependencies. It is reachable from the entry point.

- **The use:** `libb/src/lib.rs` line 4 calls `Sha256::digest(data)` from the `sha2` crate. It is SHA-256 hashing, inside the workspace crate `cbench-handler-actix-libb`.
- **Call path:** `main` registers the `/fingerprint` route on the actix server. That route's handler is `fingerprint` in `app/src/main.rs`, and it calls `cbench_handler_actix_liba::fingerprint`. This calls `cbench_handler_actix_libb::digest`, which runs the SHA-256 call.
- **Runtime check:** Without the `serve` argument, `main` sends itself `GET /fingerprint?data=hello` and prints the response. `run.txt` holds `200 2cf24dba…9824`, which is the SHA-256 of "hello". That matches the path above.
- **Unreachable uses:** I found none.

**Limit of this audit:** I could not read the third-party crate sources, such as `actix-web`, `sha2` and their transitive dependencies. They are in the Cargo registry outside the working directory, and the sandbox blocked reads there. I only audited the three workspace crates, `app`, `liba` and `libb`. I did not check whether `actix-web` with default features off has cryptographic calls of its own. Any such calls are not in this list. I can look at them if you add the registry directory with `/add-dir`.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```