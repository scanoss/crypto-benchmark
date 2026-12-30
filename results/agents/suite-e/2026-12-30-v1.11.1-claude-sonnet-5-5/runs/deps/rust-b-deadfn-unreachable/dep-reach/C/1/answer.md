The application's entry point reaches no cryptography in its dependencies. The scanner inventory was empty (0 findings), so I read the source directly.

- **Entry point:** `app/src/main.rs` calls only `cbench_deadfn_liba::checksum`. That function forwards to `libb::codec::checksum`, which is a plain XOR fold and not cryptography.
- **`libb/src/codec.rs` lines 7–9, HMAC-SHA256:** this is `sign`, which builds an `Hmac::<Sha256>` and computes a MAC. `liba::sign` wraps it, but nothing calls `liba::sign`, so it is unreachable.
- **`libb/src/codec.rs` line 18, SHA-1:** this is `legacy_digest`, which computes `Sha1::digest`. Nothing calls it, so it is unreachable.
- **`liba`:** it contains no cryptographic calls of its own.

I did not read the `hmac`, `sha2` and `sha1` crates' own source, because they weren't in the project tree. I only reported the calls into them from `libb`.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```