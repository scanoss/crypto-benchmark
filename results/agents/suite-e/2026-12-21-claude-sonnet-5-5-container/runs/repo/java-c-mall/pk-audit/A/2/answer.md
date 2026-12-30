I found two public-key uses in the project's Java source. Both are RSA signatures through the Alipay SDK, with `signType` set to "RSA2" in `AlipayConfig.java` line 56. Both are flagged, because the RSA key size is not set in the code and can't be shown to be 3072 bits. RSA2 normally means RSA with SHA-256, usually with 2048-bit keys.

**Inventory**
- **Key exchange:** none found. There is no `KeyAgreement`, TLS or SSH context creation in the project's code.
- **Certificates:** none found. There is no `CertificateFactory` or X.509 handling.
- **Signatures:**
  - `AlipayClientConfig.java` lines 19–19 builds a `DefaultAlipayClient` with the app private key, the Alipay public key and `signType` "RSA2". It signs requests and verifies responses with RSA.
  - `AlipayServiceImpl.java` lines 86–86 calls `AlipaySignature.rsaCheckV1` to verify the Alipay callback signature with the Alipay RSA public key.
- **Not public-key, so not claimed:**
  - Password hashing uses `BCryptPasswordEncoder`. It is configured in `CommonSecurityConfig.java` and `SecurityConfig.java`, but I didn't find any call that hashes a password.
  - `JwtTokenUtil.java` mentions HS512 only in a comment.
  - `OssServiceImpl.java` line 74 calls `ossClient.calculatePostSignature`, which is a vendor SDK call, so I didn't claim it. I didn't check which algorithm it uses.

**Plan (nothing changed yet)**
1. Confirm the key size of the Alipay app private key and Alipay public key in the deployment configuration.
2. Alipay's RSA2 signature is a third-party API contract, so we can't move it to ML-DSA or P-384 ourselves. Options:
   - Use RSA-3072 keys if Alipay supports them.
   - Ask Alipay for a post-quantum roadmap.
   - Wrap the integration in a single adapter so the algorithm can be swapped later.
3. Add a test for the callback verification, then change the keys or configuration.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "flagged"}
]}
```