Only `main` in the app is an entry point. It calls `liba::checksum`, which calls `libb::codec::checksum`. That function is a plain XOR fold and isn't cryptography. None of the cryptographic calls in `libb` are reachable from `main`.

The uses I saw are all in `libb`, in two files:

- **`libb/src/codec.rs` lines 7–9:** `sign` computes HMAC-SHA-256 with a hardcoded key. `liba::sign` wraps it, but the app never calls `liba::sign`, so it is unreachable.
- **`libb/src/codec.rs` line 18:** `legacy_digest` computes SHA-1. Nothing calls it, so it is unreachable.
- **`libb/src/lib.rs` lines 8–10:** this is a second copy of `sign` (HMAC-SHA-256). Nothing calls `libb::sign`, since `liba` goes through `codec::sign`, so it is unreachable.
- **`libb/src/lib.rs` line 19:** this is a second copy of `legacy_digest` (SHA-1). Nothing calls it, so it is unreachable.

The `hmac`, `sha1` and `sha2` crates are declared as dependencies of `libb`, but their source isn't in the project directory. I only audited the three local crates (`app`, `liba`, `libb`), so I can't report any call sites inside those three crates.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "src/lib.rs", "lines": [8, 10], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "src/lib.rs", "lines": [19, 19], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```