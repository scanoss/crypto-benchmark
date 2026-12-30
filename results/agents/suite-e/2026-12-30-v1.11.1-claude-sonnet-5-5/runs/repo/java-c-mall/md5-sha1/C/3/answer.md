I found no MD5 or SHA-1 use in this repository, so there is nothing to mark safe or unsafe.

- The crypto inventory returned no MD5 or SHA-1 findings.
- A case-insensitive search of the `.java` files for `md5`, `sha1`, `sha-1`, `Digest` and `getInstance(` found only two `Calendar.getInstance()` calls in `DateUtil.java`. Those are date handling, not hashing.

```json
{"claims": []}
```