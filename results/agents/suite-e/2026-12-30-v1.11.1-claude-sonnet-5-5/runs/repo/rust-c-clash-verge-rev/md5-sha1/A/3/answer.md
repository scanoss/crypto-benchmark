I found no use of MD5 or SHA-1 in this repository's Rust source. My searches of the `.rs` files for `md5`, `sha1`, `sha-1`, `digest` and `hasher` matched only these:

- `src-tauri/src/config/dns.rs` and `src-tauri/src/core/runtime_bundle.rs` hash with SHA-256.
- `src-tauri/src/core/validate.rs` uses Rust's `DefaultHasher`, which is not MD5 or SHA-1.
- The other `digest` matches are `DigestMismatch` enum values, not hash calls.

I only ran the two searches, and one shell command was denied. I did not list the `.rs` files or check them by another route. The empty claims list therefore rests on those searches alone.

```json
{"claims": []}
```