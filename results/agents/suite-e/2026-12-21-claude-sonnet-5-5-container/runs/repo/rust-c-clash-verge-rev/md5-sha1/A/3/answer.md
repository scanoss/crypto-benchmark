I found no MD5 or SHA-1 use in this repository's own Rust source.

- **Case-insensitive search:** I searched the 147 tracked `.rs` files for `md5`, `md-5`, `sha1` and `sha-1`. Nothing matched.
- **Broader search:** I also searched for `digest`, `hasher`, `openssl`, `ring::`, `crc` and `hash`. The hits were unrelated: `Ordering::SeqCst` and `String::new`, which match because they contain "crc" or "hash"-like fragments. That search was cut off at 30 lines, so I didn't see every hit. The first search was not limited that way.
- **Dependencies:** I didn't look at dependency code, since it is out of scope.

```json
{"claims": []}
```