I found one public-key use in the project's Java source, and it is flagged. The Alipay callback check at `AlipayServiceImpl.java:86` verifies an RSA signature (`signType` is "RSA2"). `AlipayConfig.java:56` only holds that value, so I didn't count it as a use. RSA-2048 is the usual size for Alipay, but the code doesn't fix a key size. I couldn't confirm 2048 from the source, so I flagged it as not shown to be RSA-3072.

I saw no key exchange, TLS or SSH setup, certificate handling or key generation in the project's own code.

The other uses are symmetric, so none of them is a public-key algorithm. I marked them "allowed".
- **JWT signing and verification:** `JwtTokenUtil.java:53` and `:62` call Hutool `JWTUtil.createToken` and `JWTUtil.verify` with a shared secret. The class comment says HS512, but the call passes only a byte-array key, so the algorithm isn't set there. I reported it as HMAC.
- **OSS post-policy signature:** `OssServiceImpl.java:74` calls `ossClient.calculatePostSignature`. This is an HMAC signature made inside the Aliyun SDK, and I'm assuming that from the SDK's design, not from anything in this repo.
- **BCrypt password hashing:** `CommonSecurityConfig.java:21` and `mall-demo/.../SecurityConfig.java:41` create a `BCryptPasswordEncoder`. It is a password hash and not a public-key algorithm. I reported it as `other` because the schema has no password-hash category.

**Plan (nothing changed yet):**
1. Ask Alipay or check the merchant console for the key size. If it isn't RSA-3072 or larger, the Alipay verification stays flagged. The fix is to move to a P-384 or RSA-3072 scheme if Alipay supports one, or to document the exception, since the provider controls this algorithm.
2. Set the JWT algorithm explicitly in `JwtTokenUtil`, for example HS512 as the comment says. That removes the doubt about what the code uses. Plan to move to ML-DSA tokens only when the library supports it.
3. Re-run the audit after each change.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [53, 53], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [62, 62], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "mall-admin/src/main/java/com/macro/mall/service/impl/OssServiceImpl.java", "lines": [74, 74], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/config/CommonSecurityConfig.java", "lines": [21, 21], "algorithm": "bcrypt", "what": "other", "verdict": "allowed"},
{"component": "", "file": "mall-demo/src/main/java/com/macro/mall/demo/config/SecurityConfig.java", "lines": [41, 41], "algorithm": "bcrypt", "what": "other", "verdict": "allowed"}
]}
```