I found no MD5 or SHA-1 uses in this repository. The inventory has 19 findings across 13 files, all in the project's own code. The hash findings are all SHA-256 (7 of them). The other algorithms are AES-256-GCM, a CSPRNG, and 4 findings with no algorithm named. Searches for "md5" and "sha1" returned nothing, so I have no claims to report.

This rests on the scanner's inventory alone. I didn't read the source files, so an MD5 or SHA-1 call the scanner missed would not show up here.

```json
{"claims": []}
```