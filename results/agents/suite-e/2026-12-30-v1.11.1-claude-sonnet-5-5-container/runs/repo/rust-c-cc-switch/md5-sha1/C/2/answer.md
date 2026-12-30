I found no use of MD5 or SHA-1 in this repository's Rust source. The crypto inventory lists no MD5 or SHA-1 findings. It reports only SHA-256, HMAC-SHA-256, CSPRNG and protocol findings. A case-insensitive search of the `.rs` files for md5 and sha1 matched only the following four places, and none of them calls a hash function:

- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` has the string prefixes `"sha1:"` and `"md5:"`. They sit in a list of secret-looking labels that the privacy filter matches against text.
- `src-tauri/src/proxy/privacy_filter/secrets.rs:696` is a comment about recognizing plain hex strings of MD5, SHA-1 and SHA-256 length.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` has sample strings `"md5: ..."` and `"sha1: ..."` used as test input.

These are string constants, a comment and test data, so none counts as a use. I report no claims and give no safe or unsafe verdicts.

```json
{"claims": []}
```