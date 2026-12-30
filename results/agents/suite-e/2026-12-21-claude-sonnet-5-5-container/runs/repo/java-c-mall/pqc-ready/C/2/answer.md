Two calls in the project create or use RSA2 signatures through the Alipay SDK. I read the signature type from the configuration and did not see the SDK's internals.

No other public-key use shows up in the project's Java source. The inventory lists only bcrypt (a password hash, which a quantum computer does not break). A search for the JCA and TLS/SSH key APIs and for the common algorithm names found nothing else.

The two uses:
- **`AlipayClientConfig.java`, line 19:** `new DefaultAlipayClient(...)` is given the app private key, the Alipay public key and the sign type `"RSA2"` (set in `AlipayConfig.java:56`). Requests to Alipay are signed with RSA-SHA256 and responses are verified with it.
- **`AlipayServiceImpl.java`, line 86:** `AlipaySignature.rsaCheckV1(...)` verifies the RSA signature on Alipay's payment notification, using the Alipay public key and the configured sign type.

RSA is broken by a quantum computer, so the repository is not ready for post-quantum cryptography. The only public-key use is this RSA signing and verification toward Alipay. A migration depends on Alipay supporting a post-quantum signature scheme, which the project cannot change on its own.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": ""},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": ""}
]}
```