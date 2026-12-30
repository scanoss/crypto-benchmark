I found no MD5 or SHA-1 use in this repository's Java source. I searched all 524 tracked `.java` files, tests included, case-insensitively for `md5`, `sha1`, `sha-1`, `sha256`, `digest` and `crypt`. No file calls `MessageDigest` or `DigestUtils`, and none names MD5 or SHA-1 as an algorithm.

The only hash-related code is password hashing with Spring Security's `BCryptPasswordEncoder`, which is neither MD5 nor SHA-1. It is created in `mall-security/.../CommonSecurityConfig.java` line 21 and in `mall-demo/.../SecurityConfig.java` line 41. Because nothing uses MD5 or SHA-1, there are no claims to rate safe or unsafe.

```json
{"claims": []}
```