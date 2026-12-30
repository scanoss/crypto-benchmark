The only cryptography in the dependencies is in `cbench-deadfn-libb`, in `libb/src/codec.rs`. The app's entry point reaches one of its uses and never reaches the other.

The call path is `main` (`app/src/main.rs:7`) → `cbench_deadfn_liba::sign` → `cbench_deadfn_libb::codec::sign`.

- **Reachable:** `codec::sign` builds an HMAC-SHA-256 object at line 7, updates it at line 8 and finalizes it at lines 9. I report this as one HMAC claim. The SHA-256 hashing happens inside that same HMAC object, so I did not add a second claim for it.
- **Unreachable:** `codec::legacy_digest` computes a SHA-1 digest at line 18. Nothing calls it, neither `liba` nor the app.
- **Not crypto:** `codec::checksum` is a plain XOR over the bytes, so I left it out.

I could not read the third-party crates (`hmac`, `sha1`, `sha2` and their dependencies). They sit in the cargo registry, outside the directory I'm allowed to read. I report only the calls I saw in the `libb` source. Any crypto calls inside those crates' own source are not listed.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```