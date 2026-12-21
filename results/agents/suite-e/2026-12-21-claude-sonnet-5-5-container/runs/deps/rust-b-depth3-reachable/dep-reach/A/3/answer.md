The only dependency crypto I could see is in `cbench-depth3-libc`, and it is reachable from the entry point. The `hmac` and `sha2` sources aren't installed on this machine (offline, no cargo registry), so I couldn't inspect their internals. I've reported only the call site that I saw.

Call path: `main` calls `run`, which calls `cbench_depth3_liba::seal`. That calls `cbench_depth3_libb::seal`, then `cbench_depth3_libc::mac`. Inside `mac`, `Hmac::<Sha256>::new_from_slice(KEY)` creates the HMAC-SHA-256 object at line 7. It is then fed data with `mac.update(data)` and finished with `mac.finalize()`, which computes the MAC. I report the one call at lines 7–9 as a single use.

I found no unreachable cryptography. `liba` and `libb` contain no crypto of their own, only pass-through calls.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```