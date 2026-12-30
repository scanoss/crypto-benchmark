The inventory lists one cryptographic use in the dependencies, and the application never reaches it. Findings 1 and 2 are the same call, `Hmac::<Sha256>::new_from_slice(KEY)`, reported twice at `src/lib.rs` line 7 of `cbench-depth3-libc`. I've counted it once.

The scanner marks the call as unreachable. Its dependency path is `liba`, then `libb`, then `libc`, so the crate is a transitive dependency three levels down. I didn't open the call chain in full, so I'm relying on the scanner's reachability flag.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"}]}
```