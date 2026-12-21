I found no MD5 or SHA-1 use in this repository, so there is nothing to mark safe or unsafe.

- The inventory search for MD5 and for SHA-1 returned no findings.
- A case-insensitive search of the `.rs` files for md5, sha1, sha-1 and the Sha1 and Md5 identifiers also found no matches.
- The inventory lists 18 findings, all in the project's own code. They cover only SHA-256 (7), AES-256-GCM (2), CSPRNG (6) and three protocol entries with no algorithm.

```json
{"claims": []}
```