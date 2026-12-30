Only one cryptographic use turned up in the dependencies, and the application never reaches it.

- **The use:** `libb` (`cbench-handler-actix-libb`) hashes data with SHA-256 in `digest()`, through the `sha2` crate (`src/lib.rs`, line 5, `Sha256::digest(data)`).
- **Call chain:** `digest()` is called by `liba::fingerprint()`, which is called by the app's `fingerprint` handler.
- **Why it's unreachable:** `main` registers only the `/health` route, so `fingerprint` is never mounted. The `/fingerprint?data=hello` request that `main` sends in its no-argument mode therefore goes to no handler. `fingerprint` is also marked `#[allow(dead_code)]`. No call path from `main` reaches `digest()`.
- **Gap in the check:** the Cargo registry sources for the other 120 or so locked dependencies aren't on disk, so I couldn't read them. I didn't look inside `actix-web`, `actix-http` or `sha2` itself. The lockfile has no TLS, SSH, signature or other hash crates, only `sha2` and its `digest` helpers. I'm reporting only what I saw in source.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```