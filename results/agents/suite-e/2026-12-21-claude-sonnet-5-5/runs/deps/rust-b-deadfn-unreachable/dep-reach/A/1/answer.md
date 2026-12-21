In this application, none of the dependency cryptography is reachable. The entry point is `app/src/main.rs`, and `main` makes one call into a dependency: `cbench_deadfn_liba::checksum(b"hello")`. That call goes through `liba::checksum` to `libb::codec::checksum`, which is a plain XOR fold, not a cryptographic operation.

The dependency source contains two cryptographic uses, both in `libb/src/codec.rs`, and neither is reachable:

- **HMAC-SHA-256 (lines 7–9):** `codec::sign` builds an `Hmac::<Sha256>` and computes the MAC. `liba::sign` wraps it, but nothing in `main` calls either one, so it is unreachable.
- **SHA-1 (line 18):** `codec::legacy_digest` calls `sha1::Sha1::digest`. Nothing calls it at all, not even `liba`, so it is unreachable.

I only read the path-dependency crates (`liba` and `libb`). The registry crates they use (`hmac`, `sha2`, `sha1`) were not in the project tree, so I report only the call sites in `libb`, not the internals of those crates.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```