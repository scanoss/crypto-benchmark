I found no MD5 or SHA-1 use in this repository's Java source, so there are no claims to report.

I searched every `.java` file, tests included, for MD5, SHA-1, `MessageDigest`, `DigestUtils`, and other digest or crypt calls. The only cryptographic calls are two `new BCryptPasswordEncoder()` constructions, in `mall-security/.../CommonSecurityConfig.java` and `mall-demo/.../SecurityConfig.java`. Those are password hashing with bcrypt, not MD5 or SHA-1. Other `PasswordEncoder` hits are imports only.

```json
{"claims": []}
```