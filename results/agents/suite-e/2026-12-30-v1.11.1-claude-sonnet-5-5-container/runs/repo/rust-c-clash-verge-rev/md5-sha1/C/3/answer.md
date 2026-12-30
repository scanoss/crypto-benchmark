I found no MD5 or SHA-1 use in this repository, so there are no claims to report.

- **Inventory:** the scanner's inventory has 19 findings. Its algorithms are AES-256-GCM, SHA-256, CSPRNG and some with no algorithm. Searches for "md5" and "sha1" returned nothing.
- **Source:** a case-insensitive search of the `.rs` files for `md5`, `sha1`, `sha-1` and `md-5` found no matches.

Because there are no uses, I gave no "safe" or "unsafe" verdicts.

```json
{"claims": []}
```