I found no MD5 or SHA-1 uses in this repository's Java source, so there is nothing to mark safe or unsafe. Three checks all came back empty:

- The crypto inventory has no MD5 findings and no SHA-1 findings.
- A search of the `.java` files for `MD5`, `SHA-1`, `SHA1`, `Md5`, `Sha1` and `DigestUtils` found nothing.
- A case-insensitive search for `MessageDigest`, `md5`, `sha1` and `Digest` found nothing either.

```json
{"claims": []}
```