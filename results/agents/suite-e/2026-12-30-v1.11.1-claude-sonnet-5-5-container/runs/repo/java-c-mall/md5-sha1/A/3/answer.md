I found no MD5 or SHA-1 use in this repository's Java source, so there is nothing to mark safe or unsafe.

I searched all the `.java` files, 524 of them, case-insensitively. The patterns covered MD5, SHA-1, `SHA1`, `DigestUtils`, `MessageDigest`, `Mac`, `Hashing` and `getInstance(`. The only hits were two `Calendar.getInstance()` calls in `DateUtil.java`, which are date code and not cryptography.

This covers only the project's own Java source. I did not look at other languages, documentation or dependency code.

```json
{"claims": []}
```