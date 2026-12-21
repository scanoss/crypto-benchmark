I found no MD5 or SHA-1 use in this repository, so there is nothing to mark safe or unsafe.

- **Inventory:** searches for MD5 and for SHA-1 both returned zero findings. The inventory's only two findings are bcrypt (a password-hashing function), and both are in project code.
- **Source search:** a case-insensitive search of the `.java` files for `MD5`, `SHA1`, `SHA-1`, `MessageDigest`, `DigestUtils` and `Digest` returned no matches.

```json
{"claims": []}
```