No, the repository isn't ready for post-quantum cryptography. I found quantum-vulnerable public-key cryptography in two places, both tied to Alipay payments with RSA2 (RSA with SHA-256). I searched all `.java` files for the usual key, signature, certificate and TLS calls (JCA, JSch, JWT and similar). Nothing else turned up.

1. **`AlipayClientConfig.java`, line 19:** `new DefaultAlipayClient(...)` is built with the app private key, the Alipay public key and the sign type from `AlipayConfig`. That sign type is `"RSA2"` (set at `AlipayConfig.java` line 56, which is a config value, so I don't report it as a use). The client signs its requests with the RSA private key and verifies Alipay's responses with the public key. I'm inferring the signing from the constructor arguments, because the Alipay library's code isn't in the repository.
2. **`AlipayServiceImpl.java`, line 86:** `AlipaySignature.rsaCheckV1(...)` verifies the RSA signature on Alipay's payment notification.

The `alipayClient.pageExecute` and `alipayClient.execute` calls (lines 73, 125 and 171) go through the same client. I don't report them separately, because the signing happens inside the library.

A quantum computer running Shor's algorithm breaks RSA, so both uses would need to move to a post-quantum scheme. Alipay's API sets the algorithm, so the migration depends on Alipay supporting a new scheme.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"}
]}
```