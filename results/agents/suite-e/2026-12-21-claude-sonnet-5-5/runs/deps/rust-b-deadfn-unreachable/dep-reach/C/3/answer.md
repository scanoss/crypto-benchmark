The application's `main` calls only `cbench_deadfn_liba::checksum`. That function calls `libb::codec::checksum`, which is a plain XOR fold and does no cryptography.

Both cryptographic uses sit in `cbench-deadfn-libb` (`libb/src/codec.rs`), a transitive dependency reached through `liba`. No call path from `main` reaches either one:
- **HMAC-SHA256 (lines 7–9):** `codec::sign` builds the MAC. `liba::sign` wraps it, but `main` never calls either.
- **SHA-1 (line 18):** `codec::legacy_digest` hashes with SHA-1. Nothing calls it.

No dependency cryptography is reachable. The scanner's inventory reports the same three findings, all unreachable. It lists the HMAC call twice, and I report it once. I report it at line 7, where the scanner located it. The MAC is only fully used across lines 7–9, but the claim covers the call.

```json
{"claims": [
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [7, 7], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```