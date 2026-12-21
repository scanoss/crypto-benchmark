The only cryptographic use I could see in the dependency sources is SHA-256, and the application reaches it.

The path runs like this:
- `main` in `app/src/main.rs` registers the `/fingerprint` route.
- The handler `fingerprint` calls `cbench_handler_actix_liba::fingerprint`, which is at `liba/src/lib.rs:1-3`.
- That function calls `cbench_handler_actix_libb::digest`.
- `digest` calls `Sha256::digest` from the `sha2` crate, at `libb/src/lib.rs:4`.

When run without `serve`, `main` sends `GET /fingerprint?data=hello` to its own server. The output in `run.txt` is `200 2cf24dba…9824`, which is the SHA-256 of "hello". That confirms the call runs.

The `#[allow(dead_code)]` on the handler is misleading, because the route registration uses it.

I couldn't inspect the third-party crates. Shell access was denied, and reads outside the project directory are blocked, so I couldn't open `~/.cargo/registry`. I also found no vendored copies in the project. That means I didn't look inside `sha2`, `actix-web` or anything else in `Cargo.lock`. With `default-features = false`, `actix-web` probably pulls in little cryptography, but I haven't confirmed that. So I report no unreachable uses, because I saw none, not because I showed there are none.

The claim below is in `libb`, which is a local path dependency. It is not a registry crate.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```