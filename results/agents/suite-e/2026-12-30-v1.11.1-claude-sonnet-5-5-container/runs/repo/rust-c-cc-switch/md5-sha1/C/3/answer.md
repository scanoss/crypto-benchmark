I found no uses of MD5 or SHA-1 in this repository's Rust source. The scanner inventory has no MD5 or SHA-1 findings. A text search of the `.rs` files turned up only the following:

- `src-tauri/src/proxy/privacy_filter/secrets.rs` line 66 is a list of label strings (`"sha1:"`, `"md5:"`) that the privacy filter matches against. Line 696 is a comment about hex-string lengths. Neither calls a hash.
- `src-tauri/src/proxy/privacy_filter/tests.rs` lines 178–179 are sample digest strings used as test data.

A second search for MD5 or SHA-1 crate calls or imports (`sha1::`, `md5::`, `use sha1`, `use md5`) found nothing. Its only hits were unrelated `RequestContext::new` calls.

I made no claims, because nothing in the code computes these hashes, so there is no safe or unsafe use to report.

```json
{"claims": []}
```