The application reaches one cryptographic use in its dependencies and never calls one other. The only dependency code with cryptographic calls is in `cbench-deadfn-libb`, a path dependency in `libb/src/codec.rs`.

I couldn't read the registry sources for `hmac`, `sha1` and `sha2`. The sandbox blocks reads outside the project directory, so I audited only the calls made from `libb`. I didn't look inside those three crates.

- **Reachable:** `main` in `app/src/main.rs` calls `cbench_deadfn_liba::sign`. That calls `cbench_deadfn_libb::codec::sign`, which computes an HMAC-SHA256 at lines 7–9 of `codec.rs`. Line 7 creates the keyed `Hmac::<Sha256>`, line 8 feeds in the data, and line 9 finalizes the MAC.
- **Unreachable:** `legacy_digest` in `codec.rs` computes SHA-1 at line 18. It is `pub`, but nothing in `liba` or the app calls it.
- **Not cryptographic:** `checksum` is an XOR fold, so I didn't report it as a use.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [18, 18], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```