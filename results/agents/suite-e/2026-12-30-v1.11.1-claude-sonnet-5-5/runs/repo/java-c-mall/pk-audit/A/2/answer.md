I found no key exchange and no certificate handling in the project's own Java code. The only public-key use is Alipay RSA2 signing and verification. I changed nothing.

**Inventory**
- **Alipay client setup** (`AlipayClientConfig.java:19`): `DefaultAlipayClient` is built with the app private key, the Alipay public key and `signType`, which `AlipayConfig.java:56` sets to `"RSA2"`. That means RSA with SHA-256. Requests to Alipay are signed with the app private key. I marked it **flagged** because the key size isn't set in code, so I can't show it is RSA-3072. Alipay keys are usually 2048-bit.
- **Alipay callback check** (`AlipayServiceImpl.java:86`): `AlipaySignature.rsaCheckV1` verifies Alipay's RSA2 signature with the Alipay public key. I marked it **flagged** for the same reason.
- **JWT signing** (`JwtTokenUtil.java:53`): `JWTUtil.createToken` signs the token with HS512, which is HMAC-SHA512. It is symmetric, not public-key, so I marked it **allowed**.
- **JWT verification** (`JwtTokenUtil.java:62`): `JWTUtil.verify` checks the same HMAC. I marked it **allowed**.
- **Password hashing**: `BCryptPasswordEncoder` in `CommonSecurityConfig.java:21` and the demo `SecurityConfig.java:41` only creates an encoder. It is a password hash, not public-key, and I didn't claim it.

**Plan (not started)**
1. Find out the actual size of the Alipay app key and of the Alipay public key. If either is below 3072 bits, rotate it to RSA-3072.
2. Alipay's gateway sets the algorithms it accepts. Check whether it supports anything beyond RSA2, such as ML-DSA. If it doesn't, record the dependency as a vendor constraint.
3. Keep the HS512 JWT. If the project later moves to asymmetric JWTs, use only allowed algorithms.
4. Add a test that fails when a new signature algorithm outside the allowed list appears.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [53, 53], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [62, 62], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"}
]}
```