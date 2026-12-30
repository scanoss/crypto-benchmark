Only one cryptographic use is visible in the dependencies, and it is reachable from the entry point.

The call chain is:
- `main` calls `run`, which calls `cbench_depth3_liba::seal`.
- That calls `cbench_depth3_libb::seal`, which calls `cbench_depth3_libc::mac`.
- `mac` is in `libc/src/lib.rs`, lines 6–10. It builds `Hmac::<Sha256>` from a fixed key, updates it with the data and finalizes it. This is HMAC-SHA256.

I report it as one HMAC claim, lines 7–9, because the SHA-256 hashing happens inside that same call. I didn't list it as a separate hash use.

The third-party crates (`hmac` 0.12.1, `sha2` 0.10.8 and their dependencies) aren't downloaded. I found no cargo registry or vendor directory, and I can't use the network. I therefore couldn't read their source, and I report no uses inside them. Any internal calls there would be unseen and unreported.

I found no cryptographic call in the app, `liba` or `libb`. I also found none that no call path reaches, so there are no "unreachable" claims.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [7, 9], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```