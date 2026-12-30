The application's entry point reaches one cryptographic use in its dependencies and never reaches another. I read the app, `liba` and `libb` sources. I couldn't read the registry sources for the `hmac`, `sha1` and `sha2` crates, so I didn't audit those crates' internals.

The call chain is `main` (`app/src/main.rs`, line 7) → `cbench_deadfn_liba::sign` → `cbench_deadfn_libb::codec::sign`.

- **Reachable:** `codec::sign` in `libb/src/codec.rs`, lines 7–9, computes an HMAC-SHA256 with a hardcoded key. It builds the `Hmac::<Sha256>`, feeds it the data and finalizes it. I report it as one claim spanning those three lines.
- **Unreachable:** `legacy_digest` in the same file, line 18, computes a SHA-1 digest. Nothing calls it. It is public in `libb`, but `liba` doesn't re-export or call it, and the app doesn't either.
- **Not a use:** `checksum` (line 13) is only an XOR fold, so it isn't cryptography. `liba::checksum` is also never called by the app.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```