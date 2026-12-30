Neither cryptographic use in the dependencies is reachable from the application's entry point. I read the source in `<workdir>`. There is no `node_modules` directory, so I read the dependency packages from `liba/` and `libb/` directly.

The entry point is `app/index.js`. It calls only `liba.checksum`, which calls `codec.checksum` in `libb`. That function is a plain XOR over the input bytes and performs no cryptography.

Both cryptographic uses sit in `libb/codec.js`, in functions that this path never calls:
- **Lines 6–8:** `sign` computes an HMAC-SHA256 with `crypto.createHmac`. `liba.sign` wraps it, but the application never calls `liba.sign`.
- **Lines 19–21:** `legacyDigest` computes a SHA-1 hash with `crypto.createHash`. Nothing calls it, not even `liba`.

```json
{"claims": [{"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [6, 8], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}, {"component": "cbench-deadfn-libb", "file": "codec.js", "lines": [19, 21], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}]}
```