No, the repository is not ready. It has quantum-vulnerable public-key cryptography in two places, both RSA signatures (the Alipay payment integration), and I found no post-quantum algorithms. The scanner inventory only lists two bcrypt findings, which are password hashing and are not broken by a quantum computer. I found the RSA uses by grepping the source.

Quantum-vulnerable uses:
- `mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java`, line 19: `new DefaultAlipayClient(...)` is built with the app private key, the Alipay public key and `signType` "RSA2" (set at `AlipayConfig.java:56`). This is RSA-SHA256 signing of requests and verifying of responses. I inferred the signing from the key and sign-type arguments, and did not see the library's internals.
- `mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java`, line 86: `AlipaySignature.rsaCheckV1(...)` verifies the RSA signature on Alipay's payment notification.

Not affected:
- The JWT handling in `mall-security/.../JwtTokenUtil.java` (lines 53, 62) uses Hutool with a shared secret. Its header comment says HS512, which is an HMAC and not public-key cryptography. I did not trace the signing algorithm in the code.
- I found no direct use of other public-key APIs in the Java source, such as `KeyPairGenerator`, `Signature`, `KeyAgreement`, `Cipher`, `SSLContext` or X.509.

Migrating means moving the Alipay signing off RSA, which depends on Alipay supporting a post-quantum scheme.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"}
]}
```