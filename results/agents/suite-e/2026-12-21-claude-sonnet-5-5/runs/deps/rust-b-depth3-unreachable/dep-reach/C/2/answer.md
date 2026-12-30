The application never reaches any cryptography in its dependencies. `main` only prints "hello". The one crypto use sits at the end of a chain that `main` never starts.

- **Entry point:** `main` in `app/src/main.rs` calls nothing from the dependencies. The function `run` calls `cbench_depth3_liba::seal`, but nothing calls `run` and it is marked `#[allow(dead_code)]`.
- **Dependency chain:** `liba::seal` calls `libb::seal`, which calls `libc::mac`. `libc::mac` (`libc/src/lib.rs`, line 7) builds an HMAC-SHA256 with `Hmac::<Sha256>::new_from_slice`. This is the only cryptographic call in the dependencies, so it is unreachable.
- **Not reported:** The inventory lists this call twice with the same lines, so I report it once. The `update` and `finalize` calls on lines 8–9 are part of the same HMAC computation, so they are not separate claims.

```json
{"claims": [{"component": "pkg:cargo/cbench-depth3-libc@1.0.0", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```