The application never reaches any dependency cryptography from its entry point. I found one cryptographic use in the dependencies, and it is unreachable.

- **Call chain:** `main()` in `app/src/main.rs` only prints "hello". The function `run()` calls `cbench_depth3_liba::seal`, but nothing calls `run()`, and it is marked `#[allow(dead_code)]`. The chain from `run()` is `liba::seal`, then `libb::seal`, then `libc::mac`.
- **The use:** `libc::mac` computes HMAC-SHA-256 with a hardcoded key (`libc/src/lib.rs`, lines 7–9). That is the only call in the dependencies that performs a cryptographic operation.
- **Not covered:** I could only read the local path crates (`liba`, `libb`, `libc`). The registry crates `hmac` and `sha2` aren't in the project directory, so I haven't listed any uses inside them. I also didn't read `app/Cargo.lock`, so I haven't confirmed which versions of those crates are locked.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```