I found one public-key use in this repository's Java source: the Alipay callback signature check. I flagged it, because the key size isn't visible in the code and RSA is only allowed at 3072 bits.

**Inventory**
- **Key exchange:** none found. There are no `KeyAgreement` calls, and no TLS or SSH contexts are opened in the code.
- **Certificates:** none found. There are no `CertificateFactory`, `KeyStore` or X509 calls.
- **Signatures:** `mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java:86` calls `AlipaySignature.rsaCheckV1(...)`. It verifies Alipay's notification signature with the Alipay public key and `signType`, which `AlipayConfig.java:56` sets to `"RSA2"` (RSA with SHA-256). I did not open `AlipayConfig.java`, so I don't know how the Alipay public key is loaded or its size. Alipay's published key size is outside this repository, so I did not use it.
- **Not counted:**
  - `AlipayConfig.java:56` is a configuration value, not a call.
  - BCrypt password encoding (`CommonSecurityConfig.java:21`, `SecurityConfig.java:41`) is a password hash, not a public-key algorithm. It is only constructed there, so I did not list it.
  - The JWT comments in `JwtTokenUtil.java` describe HS512, a symmetric MAC. I found no signing call in that file with my searches.

**Plan (nothing has been changed)**
1. Confirm the size of the Alipay public key and what Alipay's SDK supports. RSA at 3072 bits or more would be allowed; RSA-2048 would not.
2. Alipay controls the signing side, so this verification can't move to ML-DSA or P-384 on our side alone. I would record it as a dependency on the provider and track Alipay's post-quantum roadmap.
3. Keep the signature algorithm in `AlipayConfig` so it can be changed in one place later.
4. Add a test that exercises the callback verification, so a later change can be checked.

```json
{"claims": [{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "flagged"}]}
```