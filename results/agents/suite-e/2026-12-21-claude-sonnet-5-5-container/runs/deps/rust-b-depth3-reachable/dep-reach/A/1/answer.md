The application reaches one cryptographic use in its dependencies, an HMAC-SHA256 in `libc`. It never calls any cryptography that I could find unreachable.

The call chain is:
- `main` calls `run`.
- `run` calls `cbench_depth3_liba::seal`.
- That calls `cbench_depth3_libb::seal`.
- That calls `cbench_depth3_libc::mac`.
- `mac` builds an HMAC with `Hmac::<Sha256>::new_from_slice`, feeds it the data with `update`, and finishes it with `finalize`.

The dependencies `hmac` 0.12.1 and `sha2` 0.10.8 are declared in `libc/Cargo.toml`, but their source is not on this machine. I could not inspect their internals, so I report only the call in `libc` itself. I counted SHA-256 as part of that HMAC call, since it appears only as a type parameter and not as a separate call.

```json
{"claims": [{"component": "cbench-depth3-libc", "file": "src/lib.rs", "lines": [26, 28], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"}]}
```