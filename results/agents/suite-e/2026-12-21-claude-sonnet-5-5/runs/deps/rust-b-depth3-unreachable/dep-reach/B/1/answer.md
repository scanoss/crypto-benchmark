The inventory shows one cryptographic use in the dependencies, and the application never reaches it.

- The use is an HMAC-SHA256 computation at `src/lib.rs` line 7 in `cbench-depth3-libc`. It is created with `Hmac::<Sha256>::new_from_slice`.
- The dependency chain is `liba` → `libb` → `libc`.
- The scanner reports it as unreachable. It lists two findings, but both point to the same call on line 7, so I count them as one use.
- I could only check reachability through the scanner's flag. I did not open the source to trace call paths myself.
- HMAC-SHA256 is a symmetric MAC, so it is not a post-quantum concern.

```json
{"claims": [{"component": "pkg:cargo/cbench-depth3-libc@1.0.0", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```