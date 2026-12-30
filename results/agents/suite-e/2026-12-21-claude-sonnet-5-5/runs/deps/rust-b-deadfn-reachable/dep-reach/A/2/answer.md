The application's entry point reaches one cryptographic use in its dependencies. A second use, in the same file, is never called.

**Call path.** `main` calls `cbench_deadfn_liba::sign`, which calls `cbench_deadfn_libb::codec::sign`. That function computes HMAC-SHA256 at `libb/src/codec.rs` lines 7–9.

**Reachable.** The HMAC-SHA256 computation in `codec::sign` is on that path.

**Unreachable.** `codec::legacy_digest` computes SHA-1 at line 18. Nothing calls it: `liba` only exposes `sign` and `checksum`, and `main` calls only `sign`.

`codec::checksum` is a plain XOR and not cryptographic, so I did not report it.

I only read the project's own crates (`app`, `liba` and `libb`). I did not read the source of the third-party crates (`hmac`, `sha2`, `sha1`), so the internals of those crates are not listed. My Bash call to look for vendored copies was denied.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```