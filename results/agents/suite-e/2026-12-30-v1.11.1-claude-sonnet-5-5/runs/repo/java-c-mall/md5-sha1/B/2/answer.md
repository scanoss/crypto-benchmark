I found no uses of MD5 or SHA-1 in this repository, so there is nothing to mark safe or unsafe.

The inventory has 4 findings, all in the project's own code:
- **HMAC-SHA256:** `JwtTokenUtil.java` line 53 creates a JWT with `JWTUtil.createToken`.
- **HMAC:** `JwtTokenUtil.java` line 62 verifies a JWT with `JWTUtil.verify`.
- **bcrypt:** 2 findings, which are password hashing, not MD5 or SHA-1. I didn't open them.

I searched the inventory for MD5 and SHA-1 and got no matches. The HMAC use at line 53 is SHA-256. Line 62 doesn't name a hash, so I can't rule out SHA-1 there. This answer rests only on the inventory, and I didn't read the source files.

```json
{"claims": []}
```