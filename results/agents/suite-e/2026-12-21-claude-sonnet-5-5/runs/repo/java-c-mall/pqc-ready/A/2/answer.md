No, the repository is not ready. I found two uses of quantum-vulnerable public-key cryptography, both in the Alipay payment integration in `mall-portal`. In each, the RSA2 signature type (RSA with SHA-256) is configured at `AlipayConfig.java:56`.

1. `AlipayClientConfig.java:19` creates a `DefaultAlipayClient` with the app private key, the Alipay public key and sign type `RSA2`. The client signs outgoing requests with RSA and verifies Alipay's responses.
2. `AlipayServiceImpl.java:86` calls `AlipaySignature.rsaCheckV1(...)`, which verifies the RSA signature on Alipay's payment notification.

Shor's algorithm breaks RSA, so both uses would need a post-quantum signature scheme. In practice that depends on Alipay supporting one, because the RSA scheme is set by Alipay's SDK and API.

My searches also covered ECDSA, ECDH, DH, DSA, `KeyPairGenerator`, `Signature`, `Cipher`, `KeyAgreement`, `SSLContext`, X.509 and JWT. They found no other public-key use in the project's own `.java` files. I did not look into any dependency code.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"}
]}
```