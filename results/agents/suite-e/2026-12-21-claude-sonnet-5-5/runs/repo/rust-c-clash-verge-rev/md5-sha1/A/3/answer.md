This repository has no MD5 or SHA-1 uses in its own Rust source. I searched all `.rs` files, case-insensitively, for `md5`, `sha1`, `sha-1`, `Md5` and `Sha1`, and none matched. The hashing I did find uses SHA-256 (`sha2`) and Rust's `DefaultHasher`, neither of which is MD5 or SHA-1. I read only the first 30 matches of a broader hash search (the output was cut off there), so other hashing may exist that I didn't see.

With no MD5 or SHA-1 uses, there is nothing to mark safe or unsafe, so the claims list is empty.

```json
{"claims": []}
```