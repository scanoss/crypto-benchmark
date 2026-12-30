I found no MD5 or SHA-1 uses in this repository's Java source, so there are no claims to report.

I ran two searches over the `.java` files. The first looked for MD5 and SHA-1 names, such as `MD5`, `SHA-1`, `Md5`, `sha1` and `"SHA"`, and found nothing. The second looked for `MessageDigest`, `DigestUtils`, `Digest` and `getInstance(`. Its only hits were two `Calendar.getInstance()` calls in `DateUtil.java`, which are date handling and not cryptography.

This covers only Java source. If the project hashes anywhere else, such as in a dependency or in non-Java files, I did not look there.

```json
{"claims": []}
```