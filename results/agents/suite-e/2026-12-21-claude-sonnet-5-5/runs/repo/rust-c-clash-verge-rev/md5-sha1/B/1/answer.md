I found no MD5 or SHA-1 use in this repository. The inventory has 18 findings, all in the project's own code. They are SHA-256 hashing (7), AES-256-GCM (2), CSPRNG (6) and 3 protocol findings with no algorithm named. Searches for "md5" and "sha1" returned nothing. I didn't read the source files directly, so this rests on the scanner's inventory. A use the scanner missed would not show up here.

With no MD5 or SHA-1 uses, there is nothing to label "safe" or "unsafe".

```json
{"claims": []}
```