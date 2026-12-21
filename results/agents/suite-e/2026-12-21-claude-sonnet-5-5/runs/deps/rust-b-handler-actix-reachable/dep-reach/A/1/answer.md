The only cryptographic use I could see in the dependencies is reachable from the entry point. It is a SHA-256 hash in the local crate `cbench-handler-actix-libb`.

- **Call path:** `main` registers the `/fingerprint` route, and that route runs the `fingerprint` handler. The handler calls `cbench_handler_actix_liba::fingerprint`, which calls `cbench_handler_actix_libb::digest`, which calls `Sha256::digest` at `libb/src/lib.rs` line 4.
- **Confirmed by the recorded run:** `run.txt` holds `200 2cf24dba…9824`, which is the SHA-256 of "hello". Without the `serve` argument, `main` requests `/fingerprint?data=hello` from itself, so the handler does run.
- **Unreachable uses:** I found none in the local crates.
- **Not checked:** I couldn't read the third-party crates that `actix-web` pulls in, such as `sha1` or `sha2` as used by `actix-http`. They live in the cargo registry outside the permitted directory, and the shell was denied. Any cryptographic use inside them is missing from this list, so I can't say whether the app reaches it. The app builds `actix-web` with `default-features = false`, which trims some of that code.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```