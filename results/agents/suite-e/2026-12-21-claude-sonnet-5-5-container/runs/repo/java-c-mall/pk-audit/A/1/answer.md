**Inventory**

The project's own Java code makes few direct cryptographic calls. It has no key exchange, no certificate handling and no TLS or SSH setup. It has no use of `KeyPairGenerator`, `KeyFactory`, `Signature`, `KeyAgreement`, `Cipher` or `MessageDigest`. Four uses turned up:

1. `mall-portal/.../AlipayServiceImpl.java:86` calls `AlipaySignature.rsaCheckV1(...)`. It verifies an Alipay RSA signature, and the configured sign type is "RSA2" (RSA with SHA-256, set at `AlipayConfig.java:56`). The Alipay public key comes from configuration, so the code doesn't show the key size. RSA is a public-key algorithm that isn't on the allowed list, and I can't confirm 3072 bits, so I flagged it. The key size is set by Alipay, so a change here depends on what Alipay supports.
2. `mall-security/.../JwtTokenUtil.java:53` calls `JWTUtil.createToken` from Hutool. It signs a JWT with a shared secret. The header comment says HS512, but the code doesn't set the algorithm, so I recorded it as HMAC. It is symmetric, not a public-key algorithm, so I marked it allowed.
3. `JwtTokenUtil.java:62` calls `JWTUtil.verify`. It verifies the same HMAC signature, and I marked it allowed.
4. `BCryptPasswordEncoder` is created at `CommonSecurityConfig.java:21` and `mall-demo/.../SecurityConfig.java:41`. This is password hashing, not public-key cryptography. It is a constructor only, and I did not record it as a claim.

I found no use of Alipay's RSA signing in the outbound payment request. `alipayClient.pageExecute` does that signing inside the SDK, and no call in the project's source names an algorithm there, so I did not record it.

**Plan (no changes made yet)**
1. Ask Alipay or its SDK for a signing option that meets policy. If none exists, record RSA2 as an accepted exception, because the counterparty fixes the algorithm.
2. Confirm the Alipay key size in configuration. Keep RSA2 only if the key is 3072 bits or larger.
3. Keep the JWT HMAC for now. If tokens ever need asymmetric signing, use ML-DSA or P-384, and set the algorithm explicitly in `JwtTokenUtil` instead of relying on the library default.
4. Add a CI check that flags any new use of a public-key algorithm outside the allowed set.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [53, 53], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [62, 62], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"}
]}
```