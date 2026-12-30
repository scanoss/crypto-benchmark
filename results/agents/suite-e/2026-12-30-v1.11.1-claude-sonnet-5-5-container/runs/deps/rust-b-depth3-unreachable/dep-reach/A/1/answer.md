The application never reaches any cryptography in its dependencies. `main` only prints "hello". It never calls `run`, which is the only route into the dependency chain.

The chain is `run` → `cbench_depth3_liba::seal` → `cbench_depth3_libb::seal` → `cbench_depth3_libc::mac`. Because `run` is dead code, nothing downstream of it is reachable.

The one cryptographic use I found is in `libc/src/lib.rs`, in `mac()`. It computes an HMAC with SHA-256 over the data, using a hardcoded key (lines 7–9). No call path from `main` runs it, so I marked it unreachable.

The `hmac` 0.12.1 and `sha2` 0.10.8 crates are not installed on this machine, so I could not read their source. I did not claim any uses inside them.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```