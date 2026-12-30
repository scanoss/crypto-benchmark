I found no MD5 or SHA-1 uses in this repository. The inventory has 19 findings across 13 files, all in the project's own code. Searches for "md5" and "sha1" both returned nothing. The only algorithms it lists are SHA-256 (7 findings), AES-256-GCM (2), CSPRNG (6) and 4 with no algorithm named.

That means there are no "safe" or "unsafe" MD5 or SHA-1 claims to make. This rests on the scanner's inventory. I didn't read the source files, so a hash call the scanner missed wouldn't show up here.

```json
{"claims": []}
```