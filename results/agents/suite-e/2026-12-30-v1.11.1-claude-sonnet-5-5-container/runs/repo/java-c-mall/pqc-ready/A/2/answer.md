No, the repository isn't ready. I found two uses of public-key cryptography that a quantum computer breaks. Both are RSA, and both are in the Alipay payment integration.

1. `AlipayClientConfig.java:19` builds a `DefaultAlipayClient`. It is given the app private key, the Alipay public key and the sign type, which is `RSA2` (RSA with SHA-256). The client uses them to sign requests and verify responses. I recorded this as an RSA signature.
2. `AlipayServiceImpl.java:86` calls `AlipaySignature.rsaCheckV1(...)` to verify the RSA signature on Alipay's payment notification, using the Alipay public key.

The setting `signType = "RSA2"` at `AlipayConfig.java:56` is a configuration value, not a call, so I didn't count it as a use.

I searched the Java source for other key generation, signing, key agreement, certificate and TLS calls, and found none. I did not check non-Java files or the dependencies. Moving off RSA here depends on Alipay supporting a post-quantum scheme, because the algorithm is set by their API.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": ""}
]}
```