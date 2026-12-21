The application's entry point reaches HMAC-SHA-256, and the dependency-side uses are the HMAC calls in `libc`. I found no cryptographic call that the application never reaches.

The call path is `app/src/main.rs` `main` → `run` → `liba::seal` → `libb::seal` → `libc::mac`. `libc::mac` builds an HMAC keyed with SHA-256, feeds it the data and finalizes it.

I could only read the project directory. The `hmac` and `sha2` crates live in the Cargo registry, which is outside the readable directories. I did not read their internals, so I list no uses inside them. `liba` and `libb` call no cryptography themselves.

The three HMAC calls in `libc/src/lib.rs` are reported at their own lines (7, 8 and 9). I recorded them as `libc` in the claims below, using the package name `cbench-depth3-libc` as it appears in the call path. The SHA-256 hashing is part of the same HMAC use and is not reported separately.

```json
{"claims": [
{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [8, 8], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [9, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}
]}
```