I found no MD5 or SHA-1 use in this repository's Java source. I searched all `.java` files, tests included, for these terms:
- MD5 and SHA-1 in their usual spellings, including `Md5`, `Sha1` and `DigestUtils`.
- `MessageDigest`, `Digest`, `Hashing` and `Mac`.
- `getInstance(` calls.

The only `getInstance(` hits were two `Calendar.getInstance()` calls in `DateUtil.java`, which aren't cryptographic. So there are no places to rate as safe or unsafe.

```json
{"claims": []}
```