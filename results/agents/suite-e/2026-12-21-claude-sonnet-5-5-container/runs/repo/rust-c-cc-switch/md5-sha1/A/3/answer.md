I found no place in the Rust source where this repository computes MD5 or SHA-1. I searched every `.rs` file, case-insensitively, for `md5`, `sha1` and `sha-1`. That search would also catch `Sha1::new` and `Md5::new`. The four matches are all outside the definition of a use:

- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` is a keyword list of prefixes (`"sha1:"`, `"md5:"`). It is a configuration value.
- `src-tauri/src/proxy/privacy_filter/secrets.rs:696` is a comment about hex-string lengths.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178` and `:179` are sample strings in a test. They are text fed to the privacy filter, and nothing computes a hash there.

I did not check which crates are used for hashing in other files. A hash call written under a different name would not show up in this search.

```json
{"claims": []}
```