**Result:** The inventory shows no public-key cryptography in this project. It has no key exchange, no signatures and no certificates. So nothing is flagged under your P-384, RSA-3072, ML-KEM and ML-DSA rule.

The scanner found four uses, all symmetric or password-based:

| Use | Location | Verdict |
|---|---|---|
| bcrypt password hashing (`BCryptPasswordEncoder`) | `mall-demo/.../config/SecurityConfig.java:41` | allowed |
| bcrypt password hashing (`BCryptPasswordEncoder`) | `mall-security/.../config/CommonSecurityConfig.java:21` | allowed |
| HMAC-SHA256 JWT creation (Hutool `JWTUtil.createToken`) | `mall-security/.../util/JwtTokenUtil.java:53` | allowed |
| HMAC JWT verification (Hutool `JWTUtil.verify`) | `mall-security/.../util/JwtTokenUtil.java:62` | allowed |

I marked these "allowed" because none is a public-key algorithm, so your rule doesn't apply to them. Shor's algorithm doesn't threaten them. HMAC-SHA256 and bcrypt are not broken by quantum attacks, though Grover's algorithm reduces their effective strength.

**Plan.** I haven't changed anything.
1. No public-key migration is needed, because there is nothing to replace.
2. Check that the HMAC signing key from `getSigningKey()` is at least 256 bits and isn't hardcoded. I haven't looked at it, because the inventory doesn't cover key handling.
3. If you later move the JWTs to asymmetric signatures, use ML-DSA or an allowed classical algorithm, not RS256 or ES256. Allowed classical means P-384 (ES384) or RSA-3072 or larger.
4. Re-run the scan after any change. The scanner reports only calls it can detect, and it found no TLS, SSH, or certificate code in the Java source.

```json
{"claims": [
{"component": "", "file": "mall-demo/src/main/java/com/macro/mall/demo/config/SecurityConfig.java", "lines": [41, 41], "algorithm": "bcrypt", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/config/CommonSecurityConfig.java", "lines": [21, 21], "algorithm": "bcrypt", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [53, 53], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [62, 62], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"}
]}
```