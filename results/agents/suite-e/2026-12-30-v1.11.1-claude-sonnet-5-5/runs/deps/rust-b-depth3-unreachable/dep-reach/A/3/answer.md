The application never reaches any cryptography in its dependencies. The only cryptographic use I found is in `libc`, and no call path from `main` runs it.

- **Entry point:** `main` in `app/src/main.rs` only prints "hello".
- **Dead code:** `run` calls `cbench_depth3_liba::seal`, but nothing calls `run`, and it is marked `#[allow(dead_code)]`.
- **Call chain:** `liba::seal` calls `libb::seal`, which calls `libc::mac`. That function builds an HMAC-SHA256 with a hard-coded key, feeds it the data and finalizes it. Only `run` leads into this chain, so the chain is unreachable.
- **Not inspected:** The sources of the `hmac` and `sha2` crates aren't in the project directory, so I didn't inspect them. I report only the call in `libc`.

The paths are relative to the project root. The dependency crates are local path crates, so I used the directory names `liba`, `libb` and `libc` as the component names.

```json
{"claims": [{"component": "libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```