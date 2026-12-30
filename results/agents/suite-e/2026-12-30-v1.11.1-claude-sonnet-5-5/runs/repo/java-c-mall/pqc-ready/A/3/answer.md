The repository is not ready for post-quantum cryptography, but the exposure is small. I found two uses of public-key cryptography that a quantum computer breaks. Both are RSA2 (RSA with SHA-256) signatures in the Alipay payment integration in `mall-portal`.

1. `AlipayClientConfig.java`, line 19: `new DefaultAlipayClient(...)` gets the app private key, the Alipay public key and the sign type `RSA2` (set in `AlipayConfig.java`, line 56). The Alipay SDK uses these to sign outgoing requests and verify responses with RSA.
2. `AlipayServiceImpl.java`, line 86: `AlipaySignature.rsaCheckV1(...)` verifies the RSA signature on Alipay's payment notification.

I found no other public-key uses in the project's Java code. I searched for key generation, key agreement, certificates, TLS/SSH and common signature APIs, and none turned up. The JWT handling in `JwtTokenUtil.java` (lines 53 and 62) uses Hutool `JWTUtil` with the signing key from `getSigningKey()`. Its header comment says HS512, which is HMAC. That is symmetric and not broken by a quantum computer, so I left it out.

The RSA algorithm is chosen by the `signType` config value and the Alipay SDK. Moving off RSA depends on Alipay supporting a post-quantum scheme.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": ""}
]}
```