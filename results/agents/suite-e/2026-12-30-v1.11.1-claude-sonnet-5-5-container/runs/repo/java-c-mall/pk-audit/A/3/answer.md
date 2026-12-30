The only public-key cryptography in this project is RSA, used for Alipay payment signing and verification. I found no key exchange, no certificate handling and no TLS or SSH setup in the project's own Java code. Nothing has been changed.

**Inventory**
- `mall-portal/.../config/AlipayClientConfig.java:19` builds a `DefaultAlipayClient` with the app private key, the Alipay public key and `signType`. `AlipayConfig.java:56` sets that to "RSA2", which is RSA with SHA-256. The Alipay SDK signs requests with this key. The key size is not visible in the code, so I can't confirm it is 3072 bits. I flagged it.
- `mall-portal/.../service/impl/AlipayServiceImpl.java:86` calls `AlipaySignature.rsaCheckV1(...)` to verify Alipay's callback signature. It is RSA again, with the same unknown key size, so it is also flagged.

**Not reported**
- `JwtTokenUtil` signs tokens through Hutool `JWTUtil` with a shared secret (HS512 per its comment). That is a symmetric MAC, not a public-key algorithm.
- `BCryptPasswordEncoder` in `SecurityConfig.java:41` and `CommonSecurityConfig.java:21` is password hashing.
- `OssServiceImpl.java:74` calls `ossClient.calculatePostSignature`, which is inside the OSS SDK. I couldn't see which algorithm it uses.

**Plan (nothing changed yet)**
1. Confirm the RSA key sizes in the Alipay configuration (`appPrivateKey` and `alipayPublicKey`).
2. The Alipay gateway sets which algorithms it accepts, so the project can't move to ML-DSA on its own. Check whether Alipay supports it, and keep RSA2 until it does.
3. If the keys are shorter than 3072 bits, regenerate them at RSA-3072, if Alipay allows it.
4. Put the `signType` and key size in one place, so a later migration touches one file.
5. Re-run this audit after any dependency upgrade.

```json
{"claims": [{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": "flagged"}, {"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "flagged"}]}
```