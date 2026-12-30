The application's entry point is `main` in `app/src/main.rs`. It reaches one cryptographic use in the dependencies and leaves one unreachable.

- **Reachable:** `main` calls `cbench_deadfn_liba::sign`. That calls `cbench_deadfn_libb::codec::sign`, which computes HMAC-SHA256 (`Hmac::<Sha256>`) at `libb/src/codec.rs` lines 14–16. The call covers the `new_from_slice`, `update` and `finalize` steps, and I report it as one use.
- **Unreachable:** `legacy_digest` in `libb/src/codec.rs` line 25 computes SHA-1. Nothing calls it. `liba` doesn't re-export it, and `main` never references it.
- **Not a cryptographic use:** `checksum` is an XOR fold, and `liba::checksum` just wraps it. `main` never calls either.

The third-party crates (`hmac`, `sha1`, `sha2`) aren't on disk. There is no vendor directory or cargo registry, and the build is offline. I couldn't read their source, so I report only the calls in `libb`. The `hmac` and `sha2` internals that this HMAC call runs are not listed.

I did not build or run anything. I traced the call path by reading the source.

```json
{"claims": [
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [14, 16], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "cbench-deadfn-libb", "file": "src/codec.rs", "lines": [25, 25], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```