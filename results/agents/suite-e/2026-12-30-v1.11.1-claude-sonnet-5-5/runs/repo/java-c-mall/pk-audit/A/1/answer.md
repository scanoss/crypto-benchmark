## Inventory

The project is a Spring Boot mall. Its own code makes three uses that sign, verify or create a key.

1. **Alipay client** (`AlipayClientConfig.java:19`). `new DefaultAlipayClient(...)` is built with the app private key, the Alipay public key and `signType` "RSA2" (`AlipayConfig.java:56`). Requests it sends are signed with RSA-SHA256. The key size is not set in the code, so I can't confirm it is 3072 bits. I flagged it for that reason.
2. **Alipay callback verification** (`AlipayServiceImpl.java:86`). `AlipaySignature.rsaCheckV1(...)` verifies an RSA2 signature with the Alipay public key. This is flagged for the same reason.
3. **JWT signing and verification** (`JwtTokenUtil.java:53` and `:62`). Hutool `JWTUtil.createToken` and `JWTUtil.verify` use a shared secret passed as bytes. The class comment says HS512, which is HMAC. HMAC is symmetric, so I marked it allowed.

I found no key exchange, certificate handling, TLS or SSH contexts, or direct JCA calls. `BCryptPasswordEncoder` appears in the demo module (`mall-demo/.../SecurityConfig.java:41`). It is password hashing, outside the audit's categories, so I did not claim it. The OSS `calculatePostSignature` call (`OssServiceImpl.java:74`) is a vendor SDK call. I couldn't see what algorithm it uses, so I did not claim it.

I couldn't run shell commands in this session. Everything above comes from the Grep and Read results.

## Plan (no changes made)

1. Confirm the Alipay key size in the deployed configuration. If it is under 3072 bits, generate RSA-3072 keys.
2. If Alipay accepts only RSA2, keep it and record that as an exception. Plan to move to ML-DSA when Alipay supports it.
3. Keep JWT on HMAC. Make sure the secret is at least 64 bytes. If the project moves to asymmetric JWTs, use ML-DSA.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [53, 53], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [62, 62], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"}
]}
```