I found no MD5 or SHA-1 uses in this repository's Rust source. I searched all `.rs` files, 147 in total, case-insensitively for md5, sha1 and sha-1. I also searched more broadly for other hash and crypto calls.

The hashing I did find uses SHA-256 (`sha2::Sha256`) or Rust's non-cryptographic `DefaultHasher`. None of it is MD5 or SHA-1, so nothing qualifies for a safe or unsafe verdict.

```json
{"claims": []}
```