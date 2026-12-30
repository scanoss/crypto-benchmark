The application's dependencies contain two cryptographic uses. The scanner inventory was empty, so I read the source directly.

- **Reachable:** `main` calls `cbench_deadfn_liba::sign`, which calls `cbench_deadfn_libb::codec::sign`. That function computes an HMAC-SHA256 at `libb/src/codec.rs` lines 7–9, so the call path from the entry point is complete.
- **Unreachable:** `legacy_digest` is a SHA-1 hash at line 18 of the same file. Nothing calls it. `liba` doesn't re-export it, and `main` doesn't use it.
- **Not cryptographic:** `checksum` is a plain XOR, so I left it out.

The `hmac`, `sha2` and `sha1` crates are named in `libb`'s source. I didn't open their own source, and I didn't read `libb/Cargo.toml`, `liba/Cargo.toml` or `Cargo.lock`. So the answer covers only the calls in `libb`, not any crypto inside those crates.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```