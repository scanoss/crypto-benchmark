This repository has no MD5 or SHA-1 use in its own Rust code. I checked in two ways:

- **Inventory search:** it returned no MD5 or SHA-1 findings. The inventory's only hash is SHA-256, with 7 findings.
- **Source search:** a case-insensitive search of the `.rs` files for `md5`, `sha1` and `sha-1` found no matches.

With nothing to report, no claim carries a safe or unsafe verdict.

```json
{"claims": []}
```