I found no MD5 or SHA-1 use in this repository's Java source files.

I ran two searches over all `.java` files. The first looked for MD5 and SHA-1 names and spellings, including `DigestUtils`. It found nothing. The second looked for `MessageDigest`, `getInstance(` and "digest" in any case. Its only hits were two `Calendar.getInstance()` calls in `DateUtil.java`, which are date handling, not cryptography.

So there is nothing to mark safe or unsafe.

```json
{"claims": []}
```