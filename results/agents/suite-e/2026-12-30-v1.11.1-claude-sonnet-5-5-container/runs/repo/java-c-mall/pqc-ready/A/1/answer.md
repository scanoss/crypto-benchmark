No. The repository isn't ready for post-quantum cryptography. I found two uses of RSA, a public-key algorithm that a quantum computer breaks. Both are in the Alipay payment integration in `mall-portal`. I found no other public-key uses in the project's Java source, but I only searched for the common crypto APIs, so a less common one could have been missed. Neither use has a post-quantum replacement in place.

1. `AlipayServiceImpl.java`, line 86: `AlipaySignature.rsaCheckV1(...)` verifies the RSA signature on Alipay's payment notifications. It uses Alipay's public key and the configured sign type.
2. `AlipayClientConfig.java`, line 19: `new DefaultAlipayClient(...)` is given the app's RSA private key and the sign type, which `AlipayConfig.java` line 56 sets to `"RSA2"`. I take this to mean the client signs its outgoing requests with RSA-SHA256 and checks Alipay's responses against Alipay's public key. I didn't see the signing call itself, because it's inside the Alipay SDK. So this claim rests on the constructor arguments.

The `signature` hits in `OssServiceImpl` and the `Signature` imports in the aspect classes are not cryptographic calls of this kind. `OssServiceImpl` calls `ossClient.calculatePostSignature`, a call into the Aliyun OSS SDK. I didn't check which algorithm it uses, and I haven't reported it.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": ""}
]}
```