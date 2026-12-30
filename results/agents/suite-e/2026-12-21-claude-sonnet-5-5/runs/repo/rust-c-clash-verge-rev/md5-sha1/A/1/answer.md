I found no MD5 or SHA-1 use in this repository's Rust source. I searched the `.rs` files case-insensitively for `md5`, `sha1`, `sha-1` and `Sha1`, and nothing matched. A wider search for digest and hasher code turned up only SHA-256 (in `src-tauri/src/config/dns.rs` and `src-tauri/src/core/runtime_bundle.rs`) and Rust's `DefaultHasher` (in `src-tauri/src/core/validate.rs`). Neither is MD5 or SHA-1, so I made no claims and gave no safe or unsafe verdicts.

```json
{"claims": []}
```