I found no MD5 or SHA-1 uses in this repository. Searches for both algorithms returned zero findings. The inventory has 18 findings, all in the project's own code, and none of them is MD5 or SHA-1:

- SHA-256: 7
- CSPRNG: 6
- AES-256-GCM: 2
- No algorithm named (protocol findings): 3

This rests on the scanner's inventory only. I did not read the source files, so an MD5 or SHA-1 call the scanner missed would not show up here. With no uses found, there are no safe or unsafe verdicts to give.

```json
{"claims": []}
```