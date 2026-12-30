I found no MD5 or SHA-1 use in this repository's Java source, so there is nothing to mark safe or unsafe.

- **Inventory:** The crypto inventory has 4 findings, and none is MD5 or SHA-1. They are HMAC, HMAC-SHA256 and 2 bcrypt findings.
- **Source search:** A case-insensitive search of the `.java` files for `MD5`, `SHA-1`, `SHA1`, `MessageDigest`, `DigestUtils` and `getInstance` turned up only `Calendar.getInstance()` in `DateUtil.java`. That call isn't cryptographic.

```json
{"claims": []}
```