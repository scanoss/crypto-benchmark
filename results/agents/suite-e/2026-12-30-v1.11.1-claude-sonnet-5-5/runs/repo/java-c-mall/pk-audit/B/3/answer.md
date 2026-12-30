**Audit result**

The inventory shows no public-key cryptography in this project. I found no key exchange, signatures or certificates. That means nothing is flagged for the P-384, RSA-3072, ML-KEM and ML-DSA rule. The scanner reported four uses, all symmetric or password-hashing:

- `SecurityConfig.java:41` and `CommonSecurityConfig.java:21` create a `BCryptPasswordEncoder`. This is password hashing, not public-key crypto.
- `JwtTokenUtil.java:53` creates a JWT signed with HMAC-SHA256 (Hutool). It is a shared-secret MAC, not a public-key signature.
- `JwtTokenUtil.java:62` verifies that JWT with HMAC.

I marked these four as "allowed" because the rule only restricts public-key algorithms. They are not quantum-vulnerable public-key uses. I only have scanner output, so I haven't read the source myself.

**Plan (no changes made)**
1. No migration is needed for key exchange, signatures or certificates, because none exist.
2. Keep HMAC-SHA256 for the JWTs. Make sure the signing key is at least 256 bits.
3. Keep bcrypt, or move to Argon2 later if you want. Neither affects post-quantum readiness.
4. If asymmetric JWT signing (RS256 or ES256) or TLS is added later, use P-384, RSA-3072 or ML-DSA, and ML-KEM for key exchange.

```json
{"claims": [
{"component": "", "file": "mall-demo/src/main/java/com/macro/mall/demo/config/SecurityConfig.java", "lines": [41, 41], "algorithm": "bcrypt", "what": "other", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/config/CommonSecurityConfig.java", "lines": [21, 21], "algorithm": "bcrypt", "what": "other", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [53, 53], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [62, 62], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"}
]}
```