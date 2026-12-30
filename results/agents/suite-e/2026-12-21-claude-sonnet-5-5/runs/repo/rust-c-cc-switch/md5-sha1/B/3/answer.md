I found no MD5 or SHA-1 use in this repository. The inventory has 56 findings, all in the project's own code. The hash findings are all SHA-256 (25), the MACs are HMAC-SHA256 (6), and the rest are random-number generation (17) and findings with no algorithm named (8). Searches for "md5" and "sha1" returned nothing. I didn't search the source files directly, so this rests on the scanner's output.

```json
{"claims": []}
```