I found no MD5 or SHA-1 use in this repository's Java source, so I have no claims to report.

I ran two searches over all `.java` files:
- **Algorithm names:** I searched for MD5 and SHA-1 in several spellings, including `Md5`, `sha1` and `"SHA"`. Nothing matched.
- **Hashing APIs:** I searched for `MessageDigest`, `DigestUtils`, `Digest` and `getInstance(`. The only matches were two `Calendar.getInstance()` calls in `DateUtil.java`, which aren't cryptographic.

I didn't look at non-Java files or at dependency code, because both are out of scope.

```json
{"claims": []}
```