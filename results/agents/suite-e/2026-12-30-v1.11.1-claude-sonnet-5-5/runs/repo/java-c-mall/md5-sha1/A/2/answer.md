I found no MD5 or SHA-1 use in this repository's Java source. I searched the `.java` files for MD5 and SHA-1 names (including `Md5`, `Sha1` and `DigestUtils`) and got no matches. A wider search for `MessageDigest`, `Digest`, `Hashing` and `crypto` found only Spring Security's `PasswordEncoder` and `BCryptPasswordEncoder` imports, which are not MD5 or SHA-1. The other hits were unrelated `Calendar.getInstance()` calls. So there is nothing to mark safe or unsafe.

```json
{"claims": []}
```