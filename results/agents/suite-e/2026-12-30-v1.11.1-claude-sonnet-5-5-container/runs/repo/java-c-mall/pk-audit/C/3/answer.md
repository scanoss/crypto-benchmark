**Result:** I found no key exchange, no certificates and no TLS or SSH code in the project's own Java source. There are two public-key uses, and both are RSA ("RSA2") in the Alipay payment integration. I'm flagging both because the algorithm isn't one of P-384, RSA-3072, ML-KEM or ML-DSA. The scanner found only bcrypt and HMAC. I found the RSA uses with a separate grep and then read the code.

**Inventory**
- **Signatures, flagged:**
  - `AlipayServiceImpl.java:86` calls `AlipaySignature.rsaCheckV1(...)` to verify Alipay's payment-callback signature. The sign type is "RSA2", set in `AlipayConfig.java:56`. RSA2 is RSA with SHA-256.
  - `AlipayClientConfig.java:19` builds a `DefaultAlipayClient` with an app private key, an Alipay public key and the sign type. It signs outgoing requests with RSA2 and verifies the responses.
  - The key size isn't in the code. It comes from configuration, so I can't confirm it is 3072 bits. Alipay's usual key size is 2048 bits, but I haven't seen that in this project.
- **Key exchange and certificates:** none found.
- **Not public-key, so I didn't claim them:**
  - `BCryptPasswordEncoder` is a password hash. It is used in `SecurityConfig.java:41` and `CommonSecurityConfig.java:21`.
  - `JwtTokenUtil.java:53` and `:62` use HMAC-SHA256 to create and verify JWTs. This is a symmetric MAC.

**Plan** (nothing has been changed)
1. Check the configured Alipay key size. If it is below 3072 bits, or if it can't be raised, record it as an external dependency.
2. RSA2 is dictated by Alipay's gateway and SDK, so I can't swap in ML-DSA on our side. The options are:
   - Ask Alipay for RSA-3072 key support and for a post-quantum signature roadmap.
   - Keep RSA2 for now and record it as an accepted exception with an expiry date.
3. Keep the sign type and the keys in configuration only. That keeps a later algorithm change out of the code.
4. Re-run the inventory after any change.
5. Leave bcrypt and HMAC-SHA256 as they are. They aren't affected by quantum attacks on public-key cryptography.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": "flagged"}
]}
```