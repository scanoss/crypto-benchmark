No, the repository is not ready, but its quantum-vulnerable use is small. I found two uses of RSA, both tied to Alipay payments. I searched the Java source for RSA, ECDSA, ECDH, DH, DSA, `KeyPairGenerator`, `Cipher`, TLS and certificate calls and found no others.

- **`AlipayClientConfig.java`, line 19:** `new DefaultAlipayClient(...)` is built with the app private key, the Alipay public key and the sign type `RSA2` (set in `AlipayConfig.java`, line 56). The client signs requests with RSA and verifies Alipay's responses with RSA.
- **`AlipayServiceImpl.java`, line 86:** `AlipaySignature.rsaCheckV1(...)` verifies the RSA signature on Alipay's payment notification.

The JWT handling in `JwtTokenUtil.java` (lines 53, 62 and 67) is not affected. Its header comment gives the algorithm as HS512, which is HMAC, a symmetric method, so I did not report it.

Migrating these two uses depends on Alipay supporting a post-quantum signature scheme, since the algorithm is fixed by the Alipay SDK and gateway.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"}
]}
```