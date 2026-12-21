I found no MD5 or SHA-1 use in this repository's Rust source, so there is nothing to classify as safe or unsafe.

- **Searches:** I searched all `.rs` files (147 tracked) for `md5`, `sha1` and `sha-1`, in any case. Neither search matched anything. I also searched for `digest` and `hasher`. Those matches use SHA-256 (`runtime_bundle.rs`, `dns.rs`) or Rust's `DefaultHasher` (`validate.rs`). `DefaultHasher` is SipHash-based and is neither MD5 nor SHA-1.
- **Limit:** I read only the first 30 lines of the `digest`/`hasher` output, so any matches after that were not reviewed. The `md5`/`sha1` searches were complete.

```json
{"claims": []}
```