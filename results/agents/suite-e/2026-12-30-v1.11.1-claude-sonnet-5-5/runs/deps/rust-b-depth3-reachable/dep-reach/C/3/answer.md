The inventory scanner returned no findings. I read the source directly instead.

The call chain is `main` → `run` → `cbench_depth3_liba::seal` → `cbench_depth3_libb::seal` → `cbench_depth3_libc::mac`. The last function computes HMAC-SHA256 with a hardcoded key.

All of the cryptography is in `libc`, and it is reachable from the entry point. I found no unreachable cryptographic use in these path dependencies. I did not open the registry sources of `hmac` or `sha2`. The Bash tool was denied, so I couldn't list the registry. The claims cover only `libc`'s own call sites.

The two claims below are lines 7–9 of `libc/src/lib.rs`. The first is the HMAC. The second is the SHA-256 hash it is built on.

```json
{"claims": [
{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}
]}
```