I found no public-key cryptography in this project, so nothing is flagged. The inventory has only 4 findings, all in the project's own code. None is a key exchange, signature or certificate use, so there are no P-384, RSA-3072, ML-KEM or ML-DSA uses to allow either. I changed no files.

**What the inventory shows**
- **bcrypt password hashing:**
  - `mall-demo/.../config/SecurityConfig.java:41` calls `new BCryptPasswordEncoder()`.
  - `mall-security/.../config/CommonSecurityConfig.java:21` makes the same call.
  - bcrypt is a password hash, not a public-key algorithm.
- **HMAC-SHA256 for JWT tokens:**
  - `mall-security/.../util/JwtTokenUtil.java:53` creates the token with `JWTUtil.createToken`.
  - `JwtTokenUtil.java:62` checks it with `JWTUtil.verify`.
  - This is a symmetric MAC with a shared secret, not a signature scheme with a key pair.

I made all four claims "allowed" because the rule only flags public-key algorithms and these are not. Treat that as my reading of the rule, since the question doesn't say how to classify non-public-key uses. If you want them left out of the claims instead, drop those entries.

**Plan (no changes made yet)**
1. Make no algorithm migration for post-quantum purposes. The project has no public-key algorithm to replace.
2. Keep bcrypt and HMAC-SHA256 as they are. Grover's algorithm only halves the effective strength of symmetric primitives, and a 256-bit HMAC key stays adequate. Check that the JWT signing key is at least 256 bits.
3. Before any future change, check for public-key use the scanner may not see. Examples are TLS settings, certificates in configuration, and JWT libraries configured for RS256 or ES256. Static findings cover only calls in the Java code.
4. If asymmetric JWT signing or TLS is added later, use ML-DSA for signatures and ML-KEM for key exchange. P-384 or RSA-3072 are the permitted classical choices.

```json
{"claims": [
{"component": "", "file": "mall-demo/src/main/java/com/macro/mall/demo/config/SecurityConfig.java", "lines": [41, 41], "algorithm": "bcrypt", "what": "other", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/config/CommonSecurityConfig.java", "lines": [21, 21], "algorithm": "bcrypt", "what": "other", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [53, 53], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [62, 62], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"}
]}
```