**Findings.** The inventory has only 2 findings. Both are bcrypt password hashing (`new BCryptPasswordEncoder()`, cost 10, spring-security-crypto). It has no key exchange, signatures, certificates or other public-key algorithms.

- `mall-demo/src/main/java/com/macro/mall/demo/config/SecurityConfig.java:41`
- `mall-security/src/main/java/com/macro/mall/security/config/CommonSecurityConfig.java:21`

Bcrypt is a password hash, not a public-key algorithm. It is outside the P-384, RSA-3072, ML-KEM and ML-DSA rule, and it isn't vulnerable to quantum attack in the way public-key algorithms are. So I marked both uses "allowed" and flagged nothing.

**Limits.** The scanner reported no JWT signing, TLS or certificate use. I only have its inventory, so I can't rule out public-key use that it missed, for example through a library's own configuration.

**Plan.** I haven't changed any files.
1. No public-key migration is needed for the code the scanner found.
2. Optional: set the bcrypt cost explicitly, for example 12, instead of relying on the default of 10. Make this change in both config classes, or better, in one shared bean, because the two classes duplicate it.
3. Re-run the inventory after any change that adds signing, TLS or key exchange. Flag anything that isn't P-384, RSA-3072, ML-KEM or ML-DSA.

```json
{"claims": [
{"component": "", "file": "mall-demo/src/main/java/com/macro/mall/demo/config/SecurityConfig.java", "lines": [41, 41], "algorithm": "bcrypt", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/config/CommonSecurityConfig.java", "lines": [21, 21], "algorithm": "bcrypt", "what": "hash", "verdict": "allowed"}
]}
```