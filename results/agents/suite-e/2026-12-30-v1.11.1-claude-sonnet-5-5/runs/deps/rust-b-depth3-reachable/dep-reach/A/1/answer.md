The application reaches one cryptographic use in its dependencies, and it never calls any other. I read the sources with file tools only, because Bash was denied.

The call path is `main` → `run` → `cbench_depth3_liba::seal` (liba/src/lib.rs:2) → `cbench_depth3_libb::seal` (libb/src/lib.rs:2) → `cbench_depth3_libc::mac` (libc/src/lib.rs:7-9).

- **Reachable:** `cbench_depth3_libc::mac` computes HMAC-SHA256 over the input with a hardcoded key. It builds the MAC with `Hmac::<Sha256>::new_from_slice`, then calls `update` and `finalize`. I report it as one claim, lines 7–9, with algorithm HMAC. The SHA-256 here is only a type parameter of that HMAC call, so it is not a separate use.
- **Unreachable:** I found none. The three libraries contain no other cryptographic calls.
- **Not inspected:** The `hmac` and `sha2` crates' own source isn't in the project directory. There is no vendor directory, and I couldn't list the registry cache. Any cryptographic calls inside those crates are not covered.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```