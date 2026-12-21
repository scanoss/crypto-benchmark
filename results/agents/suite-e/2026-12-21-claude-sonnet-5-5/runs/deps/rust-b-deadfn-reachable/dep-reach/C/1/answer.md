I'll rely on the inventory. Findings 1 and 2 point at the same call, so I report it once.

Two uses sit in the dependency `cbench-deadfn-libb`, which the application pulls in through `cbench-deadfn-liba`. The scanner found one reachable and one unreachable. I couldn't open the source myself, because the shell was denied, so these verdicts rest on the scanner's call chains.

- **Reachable:** `src/codec.rs`, line 7, HMAC-SHA256. The call chain is `liba.sign`, then `libb::codec.sign`, then `Hmac::<Sha256>::new_from_slice`, starting from `main`.
- **Unreachable:** `src/codec.rs`, line 18, SHA-1 (`sha1::Sha1::digest`). The scanner found no call path from the entry point to it.

```json
{"claims": [
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [7, 7], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"},
{"component": "pkg:cargo/cbench-deadfn-libb@1.0.0", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```