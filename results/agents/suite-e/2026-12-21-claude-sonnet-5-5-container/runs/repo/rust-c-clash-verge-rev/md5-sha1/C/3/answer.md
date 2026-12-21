I found no MD5 or SHA-1 use in this repository. The inventory search for each algorithm returned nothing. A case-insensitive grep of the `.rs` files for `md5`, `sha1` and `sha-1` also returned nothing.

The inventory lists 18 findings, all in the project's own code. The hashes among them are all SHA-256 (7 findings). The rest are AES-256-GCM, CSPRNG and protocol entries. Since there are no MD5 or SHA-1 uses, there is nothing to mark "safe" or "unsafe".

```json
{"claims": []}
```