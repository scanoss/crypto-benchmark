**Findings:** The inventory has only 2 findings. Both are bcrypt password hashing through Spring Security's `BCryptPasswordEncoder` with the default cost of 10. The scanner found no key exchange, signatures, certificates, TLS or SSH in the project's Java code.

bcrypt is a password-hashing function, not a public-key algorithm. The P-384, RSA-3072, ML-KEM and ML-DSA rule doesn't apply to it, and quantum computers don't break it in a way that matters here. I marked both claims "allowed".

- `mall-demo/.../config/SecurityConfig.java:41` creates `new BCryptPasswordEncoder()`.
- `mall-security/.../config/CommonSecurityConfig.java:21` creates `new BCryptPasswordEncoder()`.

No public-key algorithm needs flagging.

**Plan (nothing has been changed):**
1. Make no code changes for the post-quantum migration, because there is no public-key use to replace.
2. The inventory covers only calls the scanner detected. JWT signing or HTTPS may be configured outside the Java code or through a dependency, and I haven't seen either. Check for that separately.
3. Optionally, review the bcrypt cost factor later as ordinary password-hardening work. It isn't a post-quantum issue.

```json
{"claims": [
{"component": "", "file": "mall-demo/src/main/java/com/macro/mall/demo/config/SecurityConfig.java", "lines": [41, 41], "algorithm": "bcrypt", "what": "other", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/config/CommonSecurityConfig.java", "lines": [21, 21], "algorithm": "bcrypt", "what": "other", "verdict": "allowed"}
]}
```