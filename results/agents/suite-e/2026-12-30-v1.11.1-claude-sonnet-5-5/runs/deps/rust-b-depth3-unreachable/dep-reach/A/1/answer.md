The application never reaches any of the dependency cryptography. Its entry point `main` only prints "hello".

- **Dead code:** `app/src/main.rs` has a function `run` that calls `cbench_depth3_liba::seal`. Nothing calls `run`, and it is marked `#[allow(dead_code)]`.
- **Call chain:** `liba::seal` calls `libb::seal`, which calls `libc::mac`. That function (the `cbench-depth3-libc` crate) computes HMAC-SHA256 at `libc/src/lib.rs` lines 7–9. Because `run` is never called, no path from `main` reaches it.
- **Registry crates not checked:** I could not read the source of `hmac`, `sha2` and the other registry crates. They are not in the project directory, and the sandbox blocked reads of `~/.cargo`. So I list no uses inside them. Any hashing inside `sha2` is only reachable through `libc::mac`, so it would be unreachable as well.

The HMAC-SHA256 call is the only cryptographic use I saw in a dependency. I report it once, at lines 7–9 (the keyed construction, update and finalize).

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```