The application's entry point is `main`, in `app/src/main.rs`. It calls only `cbench_deadfn_liba::checksum`. That function forwards to `libb::codec::checksum`, which is a plain XOR fold and not cryptography. None of the dependency crypto is reachable from `main`.

Two uses sit in `cbench-deadfn-libb`, in `src/codec.rs`:
- **HMAC-SHA256 (line 7):** `sign` builds the MAC with `Hmac::<Sha256>::new_from_slice`. `liba::sign` wraps it, but `main` never calls either one. It is unreachable. The scanner reported this call twice (findings 1 and 2), and I merged them into one claim.
- **SHA-1 (line 18):** `legacy_digest` calls `sha1::Sha1::digest`. Nothing calls this function, so it is unreachable.

I read the sources of `main.rs`, `liba/src/lib.rs` and `libb/src/codec.rs` to confirm the call paths. I did not look at the `hmac`, `sha2` or `sha1` crates themselves.

```json
{"claims": [
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [7, 7], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```