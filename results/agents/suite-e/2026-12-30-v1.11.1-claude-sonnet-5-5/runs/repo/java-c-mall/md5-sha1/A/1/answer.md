I found no MD5 or SHA-1 use in this repository's Java source, so there is nothing to mark safe or unsafe.

I searched every `.java` file for MD5, SHA-1, `MessageDigest`, `DigestUtils` and similar names, and none matched. The only hashing-related code is `new BCryptPasswordEncoder()` in `mall-security/.../CommonSecurityConfig.java` (line 21) and `mall-demo/.../SecurityConfig.java` (line 41). It is a password hash, and it is neither MD5 nor SHA-1, so I left it out of the claims.

I tried to run a broader shell search for the same names, but the shell was denied. The Grep search covered all the Java files, so I don't expect that to change the result.

```json
{"claims": []}
```