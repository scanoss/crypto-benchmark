Nothing in the dependencies is reachable from the entry point. I found one cryptographic use, and it is unreachable. The scanner inventory came back empty, so I read the source directly.

- `main()` in `app/src/main.rs` only prints "hello".
- `run()` calls `cbench_depth3_liba::seal`, but it is marked `#[allow(dead_code)]` and nothing calls it.
- The chain is `liba::seal`, then `libb::seal`, then `libc::mac`. It begins at `run`, which `main` never calls.
- `libc::mac` (package `cbench-depth3-libc`) computes an HMAC-SHA256 with a hardcoded key. The call is `Hmac::<Sha256>::new_from_slice`, followed by `update` and `finalize`, at lines 7–9 of `libc/src/lib.rs`. I report it as one HMAC claim.
- `libc` depends on `hmac` 0.12.1 and `sha2` 0.10.8. Their source isn't in the project tree, and I couldn't search it, so I report no uses inside them.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```