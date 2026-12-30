I found no MD5 or SHA-1 use in this repository's Rust source. A case-insensitive search of the `.rs` files for `md5`, `md-5`, `sha1` and `sha-1` returned nothing. The only hash calls I saw were SHA-256 (`sha2::Sha256`, in `config/dns.rs` and `core/runtime_bundle.rs`), which is outside the question. I did not check the rest of the broader "digest|hash" matches, because that search was capped at the first 50 lines.

```json
{"claims": []}
```