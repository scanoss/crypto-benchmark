The application's entry point reaches none of the cryptography in its dependencies.

- `main` in `app/src/main.rs` calls only `cbench_deadfn_liba::checksum`. That function calls `libb::codec::checksum`, which is an XOR fold over the bytes. It is not cryptographic.
- `liba::sign` calls `codec::sign`, but nothing calls `liba::sign`. `codec::sign` is the HMAC-SHA-256 use, at lines 7–9 of `codec.rs`, so it is **unreachable**.
- `codec::legacy_digest` computes SHA-1 at line 18 of `codec.rs`. Nothing calls it, so it is **unreachable**.

The `hmac`, `sha2` and `sha1` crates are not in the project tree, and I couldn't run a build to fetch them. I could only read the calls into them from `cbench-deadfn-libb`. Their internal code isn't covered.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```