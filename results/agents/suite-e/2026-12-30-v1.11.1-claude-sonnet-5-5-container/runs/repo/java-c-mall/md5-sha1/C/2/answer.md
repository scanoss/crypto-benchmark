I found no MD5 or SHA-1 use in this repository's Java source.

- **Inventory:** the scanner lists 4 findings. They are HMAC, HMAC-SHA256 and two bcrypt uses. None is MD5 or SHA-1.
- **Text search:** searching the `.java` files for MD5 and SHA-1 (also written SHA1 or SHA-1) returned nothing.
- **Digest APIs:** searching for `MessageDigest`, `DigestUtils` and `Hashing.` returned nothing. The only `getInstance(` calls are `Calendar.getInstance()` in `DateUtil.java`, which is not cryptographic.

So there is nothing to label "safe" or "unsafe".

```json
{"claims": []}
```