The scanner inventory came back empty, so I read the source directly. The application reaches one cryptographic use in its dependencies, and I found nothing that it never calls.

The call path is `main` → `run` → `cbench_depth3_liba::seal` → `cbench_depth3_libb::seal` → `cbench_depth3_libc::mac`.

`cbench-depth3-libc` (`libc/src/lib.rs`, lines 7–9) computes HMAC-SHA256 with a hardcoded key. It creates the HMAC at line 7, feeds in the data at line 8, and finalizes the tag at line 9. I report these three lines as one use.

The `hmac` and `sha2` crates sit below `libc`. Their sources are not in the project directory and the environment is offline, so I could not inspect their internals. I report no uses inside them.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```