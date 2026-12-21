The repository is not post-quantum ready, but its exposure is small. I found two uses of quantum-vulnerable public-key cryptography, both in the Alipay payment integration in `mall-portal`:

- **`AlipayServiceImpl.java:86`:** `AlipaySignature.rsaCheckV1(...)` verifies the RSA signature on Alipay's callback, using the Alipay public key and the `RSA2` sign type. Shor's algorithm breaks RSA, so this is vulnerable.
- **`AlipayClientConfig.java:19`:** `new DefaultAlipayClient(...)` is given the app private key, the Alipay public key and the `RSA2` sign type. The Alipay SDK uses these to RSA-sign outgoing requests and verify responses. The signing happens inside the SDK, so I'm reporting the constructor call, not a visible sign call.

`AlipayConfig.java:56` only sets `signType = "RSA2"`. That is a configuration value, not a call, so I didn't count it.

The JWT code (`JwtTokenUtil`) is in the project, but I didn't open it, so I haven't confirmed which algorithm it uses. The only JWT references my searches found were class names and a `.bearerFormat("JWT")` label. A search for RSA, EC, DH, DSA, Ed25519, X25519, `KeyPairGenerator`, `KeyAgreement`, `Signature.getInstance`, `Cipher.getInstance`, `SSLContext`, X.509 and SSH classes found nothing else in the project's Java sources.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": "vulnerable"}
]}
```