The repository has no public-key cryptography that I could confirm from the Java source, apart from two Alipay payment calls that use RSA2 (RSA with SHA-256). Those two calls are quantum-vulnerable and need a migration plan.

The scanner inventory has four findings, all in the project's own code: two bcrypt (key derivation) and two HMAC (message authentication). None of them is quantum-breakable public-key cryptography. A grep of the Java files for RSA, EC, DH, signature, key-agreement, certificate and TLS APIs found no direct JCA calls.

The scanner missed two uses, which I found by reading the code:
- **`mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java`, line 19:** `new DefaultAlipayClient(...)` is built with the app private key, the Alipay public key and the sign type `RSA2` (set in `AlipayConfig.java`, line 56). The Alipay SDK then signs requests and verifies responses with RSA. I did not look inside the SDK, so the RSA2 behaviour comes from the configured sign type, not from code I read.
- **`mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java`, line 86:** `AlipaySignature.rsaCheckV1(params, alipayPublicKey, charset, signType)` verifies the RSA signature on Alipay's callback.

The JWT handling in `JwtTokenUtil.java` (lines 53 and 62) uses Hutool with HS512, which is a symmetric HMAC. A quantum computer does not break it in the same way, so I left it out.

The repository is not ready for post-quantum cryptography. The two RSA uses depend on Alipay's SDK and server, so they can only move once Alipay offers a post-quantum signature scheme.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": "quantum-vulnerable"},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "quantum-vulnerable"}
]}
```