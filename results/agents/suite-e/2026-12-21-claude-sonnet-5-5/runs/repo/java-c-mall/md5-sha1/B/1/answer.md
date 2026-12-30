I found no MD5 or SHA-1 uses in this repository. I searched the inventory for both algorithms and got no matches. The inventory's only two findings are bcrypt key-derivation calls in the project's own code, and bcrypt isn't MD5 or SHA-1. So there is nothing to mark "safe" or "unsafe".

This answer rests on the scanner's inventory alone. I didn't read the source files, so an MD5 or SHA-1 call the scanner missed would not show up here.

```json
{"claims": []}
```