None of the cryptography in the dependencies is reachable from the application's entry point. I found it by reading the source, because the crypto inventory scan returned no findings.

The application's `main` calls only `cbench_deadfn_liba::checksum`. That function calls `libb::codec::checksum`, which is an XOR fold over the bytes and not a cryptographic operation.

The two cryptographic uses are both in `libb/src/codec.rs`, and neither has a call path from `main`:
- **HMAC-SHA256** (lines 7–9): `sign` builds the MAC, updates it and finalizes it. `liba::sign` wraps it, but `main` never calls either one.
- **SHA-1** (line 18): `legacy_digest` hashes with `sha1::Sha1::digest`. Nothing calls it.

The `hmac`, `sha1` and `sha2` crates are declared in `libb/Cargo.toml`. Their sources are not in this directory, so I could not inspect uses inside them.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```