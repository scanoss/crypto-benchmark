**No, the repository is not ready for post-quantum cryptography.** I found two uses of quantum-vulnerable public-key cryptography. Both are RSA ("RSA2", meaning RSA with SHA-256) in the Alipay payment integration in `mall-portal`.

1. `AlipayServiceImpl.java:86` calls `AlipaySignature.rsaCheckV1(...)`. It verifies the RSA signature on Alipay's payment notification, using Alipay's public key and the sign type `RSA2`.
2. `AlipayClientConfig.java:19` creates a `DefaultAlipayClient` with the app's RSA private key, Alipay's public key and the sign type `RSA2`. As I understand the Alipay SDK, this client signs outgoing requests and verifies responses. I didn't see the SDK's code, so I haven't confirmed that. This line creates the client rather than calling a signing method directly, so it is the less certain of the two.

I searched the project's Java files for the JCA key, signature and cipher classes, TLS and keystore APIs, `MessageDigest`, and JWT APIs. I found no other public-key uses. `OssServiceImpl.java:74` calls `ossClient.calculatePostSignature(...)`. I didn't count it, because I didn't see which algorithm it uses, and it is probably an HMAC. The other "signature" matches in the project are AspectJ `Signature` types and a member profile field, not cryptography.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": ""}
]}
```