The repository is not ready for post-quantum cryptography. I found two uses of quantum-vulnerable public-key cryptography, and both are RSA2 (RSA with SHA-256) in the Alipay payment integration. I found no post-quantum algorithms. I searched the Java source only, and I did not read the Alipay SDK code.

- **`mall-portal/.../config/AlipayClientConfig.java`, line 19:** `new DefaultAlipayClient(...)` is built with the app private key, Alipay's public key and `signType`. `AlipayConfig` sets `signType` to `"RSA2"` (line 56). The SDK therefore uses RSA to sign outgoing requests and to verify Alipay's responses. A quantum computer breaks RSA.
- **`mall-portal/.../service/impl/AlipayServiceImpl.java`, line 86:** `AlipaySignature.rsaCheckV1(...)` verifies the RSA signature on Alipay's callback parameters with Alipay's public key.

Other findings:
- `OssServiceImpl.java` line 74 calls `ossClient.calculatePostSignature`. I did not count it, because the Aliyun OSS post-policy signature is normally an HMAC, which a quantum computer does not break. I did not verify that in the SDK.
- The `Signature` hits in `WebLogAspect.java` and `RedisCacheAspect.java` are AspectJ method signatures, not cryptography.
- I saw no direct use of the JCA (`KeyPairGenerator`, `KeyAgreement`, `Cipher`) or of JWT RSA/ECDSA algorithms, and no SSL/TLS or SSH setup.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": ""}
]}
```