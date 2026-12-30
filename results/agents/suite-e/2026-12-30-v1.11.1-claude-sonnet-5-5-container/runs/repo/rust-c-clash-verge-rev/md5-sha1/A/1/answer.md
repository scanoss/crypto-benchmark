I searched all the project's `.rs` files, test files included, for MD5 and SHA-1 (`md5`, `sha1`, `sha-1`, `Sha1`, `Md5`). I found no matches, so the repository doesn't use either hash.

A broader search for `digest` and `hash` turned up only SHA-256 in `src-tauri/src/core/runtime_bundle.rs`, which isn't in scope for this question. The other hits were `HashMap` and `HashSet` collections and a `DigestMismatch` enum variant. None of those is a cryptographic call.

```json
{"claims": []}
```