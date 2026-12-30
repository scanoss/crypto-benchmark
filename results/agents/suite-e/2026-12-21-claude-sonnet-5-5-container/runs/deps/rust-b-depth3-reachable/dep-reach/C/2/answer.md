The inventory reports one cryptographic use in the dependencies. It is reachable from the entry point, and I found no unreachable use.

- **Where it is:** `src/lib.rs`, line 7, in `cbench-depth3-libc@1.0.0`. The call is `Hmac::<Sha256>::new_from_slice(KEY)`, which computes an HMAC-SHA256 tag.
- **Call path:** the inventory gives the chain `app.run` → `liba.seal` → `libb.seal` → `libc.mac` → `hmac`. The entry kind is `main`.
- **Duplicates:** the scanner listed this call twice, as ids 1 and 2, under two spellings of the algorithm name. I report it once.
- **Post-quantum status:** HMAC-SHA256 is a symmetric MAC. The scanner marks it not applicable for post-quantum migration.

I relied only on the inventory's reachability data. I did not open the source files to check the call chain myself.

```json
{"claims": [{"component": "pkg:cargo/cbench-depth3-libc@1.0.0", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "reachable"}]}
```