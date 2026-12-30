The only cryptographic use I could verify is in `libb`, and the application never reaches it from its entry point.

- **The use:** `libb/src/lib.rs` line 4 calls `Sha256::digest(data)` from the `sha2` crate to compute a SHA-256 hash.
- **The call chain:** `libb::digest` is called only by `liba::fingerprint`. `liba::fingerprint` is called only by the app's `fingerprint` handler. That handler is marked `#[allow(dead_code)]`, and `main` registers only `/health`.
- **Why it's unreachable:** No route reaches `fingerprint`, so the SHA-256 call never runs. The `get(addr, "/fingerprint?data=hello")` request in `main` returns a 404, which matches the `404` in `run.txt`.
- **Not checked:** The registry sources aren't on this machine, so I couldn't read `sha2` or the other crates in `Cargo.lock`. I'm reporting no uses inside them.
- **What the app enables:** `actix-web` is built with `default-features = false` and only `macros`, so TLS isn't enabled. I couldn't confirm from source that no other crate in the tree uses cryptography.

The claim points at `libb`, the dependency that makes the call. `sha2` is the library it calls.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```