I found no MD5 or SHA-1 use in this repository's Java source, so there is nothing to mark safe or unsafe.

- **Inventory:** The scanner reports 2 findings. Both are bcrypt, a password-hashing function, and both are in the project's own code. Neither is MD5 or SHA-1.
- **Text search:** Searching all `.java` files for MD5, SHA-1, `DigestUtils`, `MessageDigest` and `getInstance(` found no hash call. The only `getInstance` hits are `Calendar.getInstance()` in `DateUtil.java`, which is not cryptographic.

```json
{"claims": []}
```