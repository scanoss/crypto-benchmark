The JwtTokenUtil class isn't in the Java sources, so I can't report any JWT call from this scope. Only the Alipay verification call turned up as a public-key use.

**Inventory**
- **Key exchange:** none found.
- **Certificates:** none found.
- **Signatures:**
  - `AlipayServiceImpl.java:86` calls `AlipaySignature.rsaCheckV1(...)`. It verifies an Alipay RSA signature, and the sign type is "RSA2" (`AlipayConfig.java:56`). I can't see the key size here, because the key comes from configuration. RSA-3072 is the only allowed RSA size, so I flagged it.
  - `AlipayClientConfig.java:19` constructs `DefaultAlipayClient` with an app private key, an Alipay public key and the sign type. It builds an RSA signing client, and I flagged it for the same reason.
- **Not public-key:** BCrypt password hashing (`CommonSecurityConfig.java:21`, demo `SecurityConfig.java:41`) and OSS `calculatePostSignature` (`OssServiceImpl.java:74`). The OSS call looks like an HMAC-based signature, but I can't tell from this code, so I left both out.

**Plan (nothing changed yet)**
1. Confirm the RSA key size in the Alipay configuration. If it is under 3072 bits, or Alipay doesn't offer 3072, record an exception.
2. Raise a request with Alipay, or add a hybrid or PQ-capable layer when it is available. This is an external dependency, so it can't be done in this project's code alone.
3. Review the JWT signing algorithm in the `JwtTokenUtil` dependency.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": "flagged"}
]}
```