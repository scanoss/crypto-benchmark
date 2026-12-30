None of the cryptography in the dependencies is reachable from the application's entry point. The application's `main` calls only `liba::checksum`, which calls `libb::codec::checksum`. That function is a plain XOR fold, not a cryptographic operation.

Both cryptographic uses are in `cbench-deadfn-libb`, in `src/codec.rs`, and neither is called from `main`:
- **HMAC-SHA-256, lines 14–16 (unreachable):** `codec::sign` builds an `Hmac::<Sha256>` and computes the MAC. Only `liba::sign` calls it, and `main` never calls `liba::sign`.
- **SHA-1, line 25 (unreachable):** `legacy_digest` hashes with `sha1::Sha1::digest`. Nothing in the project calls it.

I read only the project's own crates (`app`, `liba`, `libb`). The `hmac`, `sha1` and `sha2` crates are not in the project tree and I did not read their source. I report the uses at the call sites in `libb`. I counted the SHA-256 inside the HMAC as part of that one HMAC claim, not as a separate hash use.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [14, 16], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [25, 25], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```