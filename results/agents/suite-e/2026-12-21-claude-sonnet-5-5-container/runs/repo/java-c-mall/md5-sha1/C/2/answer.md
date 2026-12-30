I found no MD5 or SHA-1 use in this repository, so there is nothing to mark safe or unsafe.

- **Inventory:** The scanner reports only two findings, both bcrypt (a password-hashing function), and neither is MD5 or SHA-1. Searching it for MD5 and for SHA-1 returned nothing.
- **Source search:** A case-insensitive search of the `.java` files for `MD5`, `SHA-1`, `SHA1`, `MessageDigest`, `DigestUtils`, `Hashing.`, `md5` and `sha1` returned no matches.

```json
{"claims": []}
```