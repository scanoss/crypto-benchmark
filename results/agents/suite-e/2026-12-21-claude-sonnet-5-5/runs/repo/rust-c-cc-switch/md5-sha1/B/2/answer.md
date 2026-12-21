I found no MD5 or SHA-1 use in this repository. The inventory has 56 findings, all in the project's own code. The hashes it lists are SHA-256 (25 findings) and HMAC-SHA256 (6 findings). The rest are CSPRNG, certificate and protocol findings, plus 8 findings with no algorithm. Searches for "md5" and "sha1" both returned zero findings.

I only have the scanner's inventory to go on. I did not read the source files, so an MD5 or SHA-1 call the scanner missed would not show up here. Since there are no uses to classify, there is nothing to mark "safe" or "unsafe".

```json
{"claims": []}
```