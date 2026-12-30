I found no MD5 or SHA-1 use in this repository's Rust code. The inventory has no MD5 or SHA-1 findings. The hash findings it does have are all SHA-256. A grep of the `.rs` files for md5 and sha1 matched only the places below, and none of them calls a hash function:

- `src-tauri/src/proxy/privacy_filter/secrets.rs:66` holds the strings `"sha1:"` and `"md5:"`. They look like keyword prefixes the privacy filter uses to spot hash-like strings.
- `src-tauri/src/proxy/privacy_filter/secrets.rs:696` is a comment about hex strings of MD5, SHA-1 and SHA-256 length.
- `src-tauri/src/proxy/privacy_filter/tests.rs:178-179` has sample strings with `md5:` and `sha1:` prefixes. They are test input for the filter.

I didn't open those files, so the descriptions of what the strings are for come from the matched lines alone.

These are strings, a comment and test data, so none of them counts as a use under your definition. I'm reporting no claims, and there are no safe or unsafe verdicts to give.

```json
{"claims": []}
```