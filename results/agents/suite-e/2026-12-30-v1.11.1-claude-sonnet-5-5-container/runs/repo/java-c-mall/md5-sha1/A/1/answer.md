I found no MD5 or SHA-1 use in this repository's Java source, so I'm reporting no claims.

I searched all the project's `.java` files (524 are tracked) for MD5 and SHA-1 under every name I could think of: `MD5`, `SHA-1`, `SHA1`, `MessageDigest`, `DigestUtils` and `Hashing`. None matched. The only `getInstance(` calls are `Calendar.getInstance()` in `DateUtil.java`, which isn't cryptographic.

The hashing and crypto I did see is something else:
- **Passwords:** `BCryptPasswordEncoder` in `SecurityConfig.java` (mall-demo) and `CommonSecurityConfig.java` (mall-security).
- **JWT:** `JwtTokenUtil.java` mentions HMACSHA512 only in a comment. I didn't check whether the code itself calls HMAC.

I only looked at Java files. Other file types, such as SQL data, aren't in scope.

```json
{"claims": []}
```