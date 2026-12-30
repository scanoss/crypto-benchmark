I found no MD5 or SHA-1 use in this repository's Java source, so there is nothing to report and no claim to mark safe or unsafe.

- **Inventory:** searches for MD5 and SHA-1 returned no findings. The inventory's only entries are two bcrypt key-derivation findings, which are neither MD5 nor SHA-1.
- **Source search:** a case-insensitive search of the `.java` files for MD5, SHA-1, SHA1 and the common `DigestUtils` md5/sha1 helpers returned no matches.

```json
{"claims": []}
```