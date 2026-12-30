I found no MD5 or SHA-1 uses in this repository. The inventory search returned zero findings for each algorithm.

The inventory has 67 findings across 39 files, all in the project's own code. Its hash findings are all SHA-256 (36), and its MAC findings are all HMAC-SHA-256 (3). The rest are CSPRNG (17), certificates and protocols, and 11 entries with no algorithm. None of these is MD5 or SHA-1, so there is nothing to mark safe or unsafe.

I relied only on the scanner's inventory and did not read the source files. A call the scanner missed would not appear here.

```json
{"claims": []}
```