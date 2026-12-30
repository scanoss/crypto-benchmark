The application never reaches any dependency cryptography. `main` only prints "hello". `run`, the one function that calls into `liba`, is dead code, and nothing calls it.

The call chain `run` → `liba::seal` → `libb::seal` → `libc::mac` ends in one cryptographic use. It is in `libc/src/lib.rs`, where `mac` computes an HMAC-SHA-256 over the data with a hardcoded key:
- Line 7 creates the HMAC with SHA-256 (`Hmac::<Sha256>::new_from_slice`).
- Line 8 feeds in the data (`update`).
- Line 9 computes the tag (`finalize`).

I report it as one claim, lines 7–9, with verdict "unreachable" because no path from `main` runs it.

The sources of the `hmac` and `sha2` crates aren't in the project. There is no vendor directory or registry copy, and I couldn't fetch them. So I did not inspect their internals. I report no uses inside them.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```