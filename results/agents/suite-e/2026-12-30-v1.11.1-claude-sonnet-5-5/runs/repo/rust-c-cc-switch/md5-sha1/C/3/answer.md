I found no MD5 or SHA-1 uses in this repository. The inventory has no MD5 or SHA-1 findings. It lists only SHA-256, HMAC-SHA-256 and CSPRNG calls. I also searched every `.rs` file for md5, sha1 and sha-1 in any case. That search matched only text and test data, and none of it calls a hash function:

- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` has the strings `"sha1:"` and `"md5:"` in a keyword list the privacy filter uses to spot secrets.
- `src-tauri/src/proxy/privacy_filter/secrets.rs:696` is a comment about hex strings with the lengths of MD5, SHA-1 and SHA-256 digests.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` has sample strings such as `"md5: 9f86d0…"` and `"sha1: da39a3…"`. They are test input for the secret detector.

None of these hash anything, so they are not uses under your definition, and I made no claims for them.

```json
{"claims": []}
```