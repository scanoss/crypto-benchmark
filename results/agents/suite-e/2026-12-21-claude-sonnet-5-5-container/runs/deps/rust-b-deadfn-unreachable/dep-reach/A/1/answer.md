The application's entry point reaches no cryptography in its dependencies. Both cryptographic uses I found are never called.

The call chain is `main` → `cbench_deadfn_liba::checksum` → `cbench_deadfn_libb::codec::checksum`. That last function only XORs the bytes together, which is not cryptography.

- **Unreachable HMAC-SHA-256:** `codec::sign` in `libb/src/codec.rs` builds `Hmac::<Sha256>`, updates it and finalizes it (lines 22–24). `liba::sign` wraps it, but nothing in `main` calls either one.
- **Unreachable SHA-1:** `codec::legacy_digest` (line 33) calls `sha1::Sha1::digest`. Nothing calls it, not even `liba`.

The registry sources for `hmac`, `sha1` and `sha2` are not installed (there is no `~/.cargo/registry/src`), so I could not inspect their internals. I report only the calls made from `libb`, which is where the application's dependency code invokes them. `liba` and `libb` are path dependencies inside the project.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [22, 24], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [33, 33], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```