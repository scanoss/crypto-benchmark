The application reaches one cryptographic use in its dependencies. It is a SHA-256 hash in `libb`, and the application calls it.

- **Call path:** `main` registers the `/fingerprint` route. That route calls `fingerprint` in the app. That calls `cbench_handler_actix_liba::fingerprint` (`liba/src/lib.rs`, line 2), which calls `cbench_handler_actix_libb::digest`. `digest` runs `Sha256::digest` at `libb/src/lib.rs` line 7.
- **The route handler is reachable:** the handler is marked `#[allow(dead_code)]`, but it is registered with `.route("/fingerprint", ...)`. The default run, without `serve`, sends `GET /fingerprint?data=hello` and prints the result. `run.txt` holds `200 2cf24dba…9824`, which is the SHA-256 of "hello".
- **Unreachable uses:** I found none.
- **Not checked:** the crate sources for `sha2`, `digest` and `actix-web` are not on this machine. There is no vendor directory or cargo registry, and I could not use the network. That means I could not read the code inside those crates. `Cargo.lock` lists only `sha2` and `digest` as crypto-related packages. It has no TLS, `ring`, `rand` or HMAC packages. The only crypto call I saw is the one in `libb`, so that is the only one I report.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```