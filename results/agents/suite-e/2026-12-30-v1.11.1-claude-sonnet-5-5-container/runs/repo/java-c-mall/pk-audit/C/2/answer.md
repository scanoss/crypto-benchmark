I found no key exchange, signatures or certificates in this repository's Java code, so nothing is flagged. The scanner reported 4 findings. A follow-up search of the `.java` files for the usual JCA and TLS calls found no public-key use. I changed no files.

**Inventory**

| Area | Finding |
|---|---|
| Key exchange | None |
| Public-key signatures | None |
| Certificates | None |
| bcrypt password hashing | `BCryptPasswordEncoder` in `SecurityConfig.java:41` and `CommonSecurityConfig.java:21` |
| JWT HMAC-SHA256 signing | `JWTUtil.createToken` in `JwtTokenUtil.java:53`, using Hutool |
| JWT HMAC verification | `JWTUtil.verify` in `JwtTokenUtil.java:62`, using Hutool |

- **Not public-key:** bcrypt and HMAC are a password hash and a symmetric MAC, so they fall outside your rule. I still listed them as claims and marked them "allowed".
- **Alipay setting:** `AlipayConfig.java:56` sets `signType = "RSA2"`. That is a configuration string, not a cryptographic call, so I didn't report it. If the Alipay SDK uses it to sign requests, that signing is RSA with an unknown key size. It would need a manual check of the key length, because only RSA-3072 is allowed.

**Plan (nothing changed yet)**
1. Confirm whether the Alipay integration signs requests with RSA2. If it does, check the key size and plan a move to RSA-3072 or later. The move depends on what Alipay supports.
2. Leave bcrypt and HMAC-SHA256 as they are. HMAC-SHA256 is not broken by quantum attacks, but make sure the signing key is at least 256 bits.
3. Add a scanner or CI rule that flags any new RSA, EC or DH use that isn't P-384, RSA-3072, ML-KEM or ML-DSA.

```json
{"claims": [
{"component": "", "file": "mall-demo/src/main/java/com/macro/mall/demo/config/SecurityConfig.java", "lines": [41, 41], "algorithm": "bcrypt", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/config/CommonSecurityConfig.java", "lines": [21, 21], "algorithm": "bcrypt", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [53, 53], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [62, 62], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"}
]}
```