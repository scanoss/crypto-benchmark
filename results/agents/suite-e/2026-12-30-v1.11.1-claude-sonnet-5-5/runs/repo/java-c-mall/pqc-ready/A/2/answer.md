No, the repository is not ready for post-quantum cryptography. I found two uses of public-key cryptography that a quantum computer breaks. Both are RSA, in the Alipay payment integration. I found nothing else of this kind.

- **`mall-portal/.../config/AlipayClientConfig.java`, line 19:** `new DefaultAlipayClient(...)` is built with the app private key, the Alipay public key and the sign type `RSA2` (RSA with SHA-256). The Alipay SDK uses it to sign requests and verify responses.
- **`mall-portal/.../service/impl/AlipayServiceImpl.java`, line 86:** `AlipaySignature.rsaCheckV1(...)` verifies the RSA signature on Alipay's payment notification.

The JWT code in `JwtTokenUtil.java` is not affected. Its header comment gives HS512, which is HMAC and symmetric. It signs and verifies at lines 53 and 62 through Hutool's `JWTUtil` with a shared signing key. I did not open `getSigningKey()` to confirm the key type.

The RSA algorithm is set in the configuration (`signType = "RSA2"`) and the SDK does the actual signing. Moving to post-quantum signatures would depend on Alipay supporting them.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": ""}
]}
```