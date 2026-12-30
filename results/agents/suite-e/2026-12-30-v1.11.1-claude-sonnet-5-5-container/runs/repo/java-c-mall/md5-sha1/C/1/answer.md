I found no MD5 or SHA-1 use in this repository, so there are no claims to report, safe or unsafe.

- **Inventory:** The scanner lists 4 findings, all in the project's own code. They are HMAC, HMAC-SHA256 and two bcrypt uses. None is MD5 or SHA-1.
- **Source search:** A case-insensitive search of the `.java` files for `MD5`, `SHA-1`, `SHA1`, `MessageDigest`, `DigestUtils`, `Hashing.` and `md5` found nothing.

I didn't open the HMAC findings to check which hash they use. The HMAC-SHA256 finding names SHA-256, and the plain HMAC finding has no hash name in the summary. The source search found no MD5 or SHA-1 anywhere, so I don't expect either to use them.

```json
{"claims": []}
```