I found no MD5 or SHA-1 uses in this repository. I searched the inventory for both algorithms and each search returned no findings. The inventory holds only 4 findings in total: 2 HMAC or HMAC-SHA256 (mac) and 2 bcrypt (kdf). None of these is MD5 or SHA-1, so I made no claims.

The inventory may not catch everything. For example, a hash chosen by a string parameter that the scanner couldn't resolve may be missing. I did not review the source files directly.

```json
{"claims": []}
```