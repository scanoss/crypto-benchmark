I found no MD5 or SHA-1 use in this repository's Rust source. I searched every `.rs` file case-insensitively for `md5`, `md-5`, `sha1`, `sha-1` and `Sha1`, and there were no matches.

I also searched for broader hash terms (`digest`, `hasher`, `Sha\d`, `hash`) and looked at the first 60 matches. The only hash calls in them are SHA-256, in `src-tauri/src/config/dns.rs` and `src-tauri/src/core/runtime_bundle.rs`. SHA-256 is outside what you asked about. The rest of the matches were `HashMap`/`HashSet` types and `Hash` derives, which are not cryptographic. That search was capped at 60 results, so it does not cover every file. The MD5 and SHA-1 search was not capped.

Since there are no uses, there are no safe or unsafe verdicts to give.

```json
{"claims": []}
```