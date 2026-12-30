I found no MD5 or SHA-1 use in this repository's Rust source. I searched all 147 tracked `.rs` files for `md5`, `sha1`, `sha-1` and related names, and the first search returned no matches. A second, broader pass for `digest`, `Sha`-prefixed names and `hash` only showed me its first 30 lines, because the output was cut off. It did show SHA-256 in `src-tauri/src/config/dns.rs`, which falls outside this question. I did not list the Cargo dependencies or check for hash crates imported under other names.

Because no use was found, I have no "safe" or "unsafe" claims to make.

```json
{"claims": []}
```