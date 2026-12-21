I found no MD5 or SHA-1 uses in this repository's Rust source. The crypto inventory has no MD5 or SHA-1 findings, and I confirmed that with a direct search of the `.rs` files.

The search matched only a few strings, and none of them is a hash call:
- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` is the `"sha1:"` and `"md5:"` prefixes in a list of secret-detection keywords.
- `src-tauri/src/proxy/privacy_filter/secrets.rs:696` is a comment about hex strings of MD5, SHA-1 and SHA-256 length.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` is sample text containing `md5:` and `sha1:` strings, used as test input.

The code never computes an MD5 or SHA-1 hash. I also searched for `Md5`, `Sha1`, `sha1::`, `md5::` and similar crate names and found nothing. With no calls to report, there are no safe or unsafe verdicts to give.

```json
{"claims": []}
```