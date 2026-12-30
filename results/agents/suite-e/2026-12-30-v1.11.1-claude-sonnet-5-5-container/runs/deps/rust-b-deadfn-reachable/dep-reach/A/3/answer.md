Only `libb` makes cryptographic calls directly. Its file is `libb/src/codec.rs`. I read the sources of `app`, `liba` and `libb`. I didn't inspect the registry crates `hmac`, `sha1` and `sha2`, and I didn't report their internals.

**Reachable**
- `main` calls `liba::sign`. That calls `libb::codec::sign`, which computes HMAC-SHA-256 with a hardcoded key. The calls are at lines 14–16: `Hmac::<Sha256>::new_from_slice`, `update` and `finalize`.

**Unreachable**
- `libb::codec::legacy_digest` (line 25) computes SHA-1 with `sha1::Sha1::digest`. Nothing calls it. `liba` doesn't wrap it and `main` doesn't call it.

`checksum` is a plain XOR and isn't cryptographic, so I left it out.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [14, 16], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [25, 25], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```