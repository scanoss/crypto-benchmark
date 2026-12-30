Not ready: I found three places where the code uses RSA, which a quantum computer breaks. All three are in the Alipay payment integration, and the RSA is applied inside the Alipay SDK rather than by the project's own crypto code.

1. `AlipayServiceImpl.java:86` calls `AlipaySignature.rsaCheckV1(...)`. It verifies the signature on Alipay's payment notification with Alipay's RSA public key. The sign type is "RSA2", which is RSA with SHA-256.
2. `AlipayClientConfig.java:19` creates a `DefaultAlipayClient` with the app private key, the Alipay public key and the sign type. The client signs outgoing requests with RSA2 and verifies Alipay's responses.
3. `AlipayConfig.java:56` sets `signType = "RSA2"`. This is only a configuration value, so I did not count it as a use of its own and left it out of the JSON block.

The scanner's inventory had four findings, all non-public-key: HMAC, HMAC-SHA256 and two bcrypt. Quantum computers don't break those in the same way. A grep for other public-key APIs (key pairs, signatures, key agreement, TLS contexts, X.509) in the Java files found nothing else.

The RSA keys here belong to Alipay's protocol. Moving off RSA depends on Alipay supporting a post-quantum scheme in its SDK.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "quantum-vulnerable"},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": "quantum-vulnerable"}
]}
```