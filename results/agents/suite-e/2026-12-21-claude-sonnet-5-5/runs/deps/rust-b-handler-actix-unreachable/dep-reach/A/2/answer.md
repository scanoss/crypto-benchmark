The only cryptographic use I could see in the dependencies is one SHA-256 call, and the entry point never reaches it.

- **Where it is:** `libb/src/lib.rs` line 4 calls `Sha256::digest(data)`. This is the `cbench-handler-actix-libb` crate, a path dependency reached through `liba`.
- **Why it's unreachable:** `liba::fingerprint` calls `libb::digest`. The only caller of `liba::fingerprint` is `fingerprint` in `app/src/main.rs`, which is marked `#[allow(dead_code)]`. `main` registers only the `/health` route, so nothing routes to `fingerprint`. The request that `main` sends to `/fingerprint?data=hello` therefore gets no handler.
- **What I couldn't check:** the third-party crates that actix-web pulls in are not in the project directory. They are in the Cargo registry under `~/.cargo`, which I'm not allowed to read. I could not inspect their source or check them for hashing or TLS calls. `actix-web` is built with default features off, so TLS and similar features should be off, but that is an expectation, not something I saw. If you add `~/.cargo` as a readable directory, I can check them.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```