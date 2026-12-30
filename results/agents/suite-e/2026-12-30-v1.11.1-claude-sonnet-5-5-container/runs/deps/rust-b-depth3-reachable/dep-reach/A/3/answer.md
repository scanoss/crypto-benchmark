The app calls cryptography in only one dependency, `cbench-depth3-libc`, and that use is reachable. The dependency sources for `hmac` and `sha2` aren't on this machine, so I couldn't inspect their internals and have no claims inside them.

The call path is `main` → `run` → `liba::seal` → `libb::seal` → `libc::mac`. `libc::mac` is at `libc/src/lib.rs`, lines 25–29, and does the following:
- **HMAC:** line 26 creates an HMAC with `Hmac::<Sha256>::new_from_slice`. Lines 27 and 28 update it with the data and finalize it.
- **SHA-256:** it is the hash inside that HMAC. I report it as part of the same call, not as a separate use.

I found no cryptographic use in the other dependencies (`liba`, `libb`) that the app never calls. Both are pure pass-throughs.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [26, 28], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```