**Audit result.** The project's public-key use is two RSA operations in the Alipay payment integration. Both are flagged, and I changed no files.

The scanner found only two bcrypt password-hashing calls. I added a grep of the Java source and found the Alipay and JWT calls below. The code has no key exchange, no certificate handling, no TLS or SSH setup, no P-384, no ML-KEM and no ML-DSA.

**Public-key uses (flagged)**
- `AlipayClientConfig.java:19` builds a `DefaultAlipayClient` with the app private key, the Alipay public key and sign type `RSA2` (`AlipayConfig.java:56`). This signs requests with RSA, which is RSA-2048 with SHA-256 in Alipay's usual setup. The key size is set by the key configured at runtime, so I can't confirm it from the code. If it isn't RSA-3072, it is flagged.
- `AlipayServiceImpl.java:86` calls `AlipaySignature.rsaCheckV1(...)`, which verifies an RSA signature on the payment callback. It is flagged for the same reason.

**Symmetric and hashing uses (allowed, since they are not public-key)**
- `JwtTokenUtil.java:53` creates a JWT with `JWTUtil.createToken`. The class comment says HS512, which is HMAC. I did not confirm the algorithm in the call itself.
- `JwtTokenUtil.java:62` verifies the JWT with `JWTUtil.verify`, using the same HMAC key.
- `SecurityConfig.java:41` in mall-demo and `CommonSecurityConfig.java:21` in mall-security each create a `BCryptPasswordEncoder`, which hashes passwords with bcrypt.

**Plan (nothing changed yet)**
1. Confirm the size of the Alipay RSA keys in the configuration. Alipay controls the signature scheme, so check whether it supports anything stronger than RSA2. If it doesn't, document the exception.
2. Because a quantum computer could break RSA, plan to move to ML-DSA once Alipay offers it. Until then, keep the RSA use isolated behind `AlipayClientConfig` and `AlipayServiceImpl`.
3. Treat HMAC-SHA512 for JWT and bcrypt as acceptable. Neither is a public-key algorithm, and both are considered quantum-safe enough for now.
4. Re-run the scan after any change to confirm nothing new appears.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [53, 53], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [62, 62], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "mall-demo/src/main/java/com/macro/mall/demo/config/SecurityConfig.java", "lines": [41, 41], "algorithm": "bcrypt", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/config/CommonSecurityConfig.java", "lines": [21, 21], "algorithm": "bcrypt", "what": "hash", "verdict": "allowed"}
]}
```