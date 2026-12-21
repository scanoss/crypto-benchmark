I found no MD5 or SHA-1 uses in this repository, so there is nothing to mark safe or unsafe.

The inventory covers 443 findings across 159 files, all in the project's own code. Searching it for MD5 and for SHA-1 returned no matches. The hash findings are SHA-256 (231) and SHA-512 (4). The only other hashing algorithm is HMAC-SHA-256. A search for hash findings with no named algorithm also returned nothing, so no MD5 or SHA-1 call is hiding behind an unlabelled entry.

This rests on the scanner's inventory alone. I did not read the source files directly.

```json
{"claims": []}
```