Two cryptographic uses sit in the application's dependencies. Both are in `cbench-deadfn-libb`, which `cbench-deadfn-liba` pulls in. I read the source directly, because the scanner inventory returned no findings.

- **Reachable:** `main` calls `liba::sign`, which calls `libb::codec::sign`. That function computes HMAC-SHA256 with a hard-coded key at lines 14–16 of `libb/src/codec.rs`. I reported the SHA-256 inside the HMAC as part of that one use, not as a separate claim.
- **Unreachable:** `legacy_digest` computes SHA-1 at line 25 of the same file. Nothing calls it, and `liba` doesn't re-export it.
- **Not cryptographic:** `checksum` is an XOR fold, so I left it out.

I only looked at the code in the project folder. The registry crates (`hmac`, `sha1`, `sha2` and their own dependencies) aren't in the folder, so I didn't list the primitives inside them.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [14, 16], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [25, 25], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```