The application reaches one cryptographic use in its dependencies, and I found no unreachable ones.

The call chain is `main` → `run` → `cbench_depth3_liba::seal` → `cbench_depth3_libb::seal` → `cbench_depth3_libc::mac`. In `libc/src/lib.rs`, `mac` builds an HMAC-SHA256 object from a hardcoded key, feeds it the data and returns the tag. That happens at lines 7–9.

The `hmac` and `sha2` crate sources aren't in the project directory, so I couldn't inspect them. I only report calls I saw in source, and the calls inside those crates weren't visible to me. The SHA-256 hashing here is part of the HMAC at line 7, so I report it as one HMAC use rather than a separate hash.

The path crates `liba` and `libb` only forward calls and contain no cryptography of their own.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "libc/src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```