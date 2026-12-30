I've read the app and its two path dependencies. The one cryptographic call I found in them is unreachable. I couldn't read the registry sources for the third-party crates, so that part isn't checked.

- **Entry point:** `main` in `app/src/main.rs` registers only `/health` (line 36). The `fingerprint` handler that calls `liba::fingerprint` is `#[allow(dead_code)]` and never routed. The self-test request to `/fingerprint?data=hello` therefore gets a 404, which matches `run.txt`.
- **The call:** `liba::fingerprint` calls `libb::digest`, and `digest` runs `Sha256::digest` at `libb/src/lib.rs` line 4. No path from `main` reaches it, so it is unreachable.
- **Not checked:** `sha2` is the only crypto crate in `Cargo.lock`. The internals of `sha2` and `actix-web`'s other dependencies live in `~/.cargo/registry`, which my read permissions block. I'm not claiming any uses there. If you add that directory with `/add-dir`, I can check those crates too.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```