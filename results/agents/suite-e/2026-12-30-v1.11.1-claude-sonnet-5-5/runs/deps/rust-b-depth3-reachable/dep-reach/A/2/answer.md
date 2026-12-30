The application's entry point does reach cryptography, through one dependency chain. The registry sources of `hmac` and `sha2` aren't in the project tree, and I couldn't read `~/.cargo`. So I report only the call site in `cbench-depth3-libc` and no uses inside `hmac`, `sha2` or the other registry crates.

The call path is:
- `main` in `app/src/main.rs` (line 12) calls `run`.
- `run` (line 8) calls `cbench_depth3_liba::seal`.
- `liba` (`seal`, line 2) calls `libb::seal`.
- `libb` (`seal`, line 2) calls `libc::mac`.
- `libc::mac` (`libc/src/lib.rs`, lines 7–9) builds an HMAC-SHA-256 with a hard-coded key, feeds it the data and finalizes it.

I found no other cryptographic call in the dependencies I could read, so nothing is reported as unreachable. I report the HMAC-SHA-256 use as one claim, covering lines 7–9, because it is a single computation.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```