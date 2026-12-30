I found no MD5 or SHA-1 use in this repository. The inventory has 67 findings, all in the project's own code. Its only hash is SHA-256 (36 findings), and it also lists HMAC-SHA-256, CSPRNG, protocol and certificate entries. Searches for "md5" and "sha1" both returned nothing.

This rests on the scanner's inventory alone. I didn't read the source files, so an MD5 or SHA-1 call the scanner missed wouldn't show up here.

There are no claims to report, so no use gets a "safe" or "unsafe" verdict.

```json
{"claims": []}
```