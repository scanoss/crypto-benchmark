I found two public-key uses, and both are flagged. I made no changes.

**Inventory**
- **Signature verification:** `AlipayServiceImpl.java` line 86 calls `AlipaySignature.rsaCheckV1(...)` with sign type `RSA2` (RSA with SHA-256). The code doesn't fix the key size. RSA is flagged because I can't confirm it is 3072-bit.
- **Request signing:** `AlipayClientConfig.java` line 19 creates a `DefaultAlipayClient` with the app private key and sign type `RSA2`. The client signs outgoing requests with RSA and verifies Alipay's responses against the Alipay public key. The key size is not visible here either, so it is flagged.
- **Not reported:** I found no key exchange, certificate handling or TLS setup in the Java source. I did not report the JWT and password-hashing code (below). It is symmetric or hash-based, not public-key, and you asked about key exchange, signatures and certificates.
  - JWT tokens use HMAC-SHA512, but I only saw this in a comment in `JwtTokenUtil.java`, not in a call.
  - `BCryptPasswordEncoder` is used for password hashing in `CommonSecurityConfig.java` and the demo `SecurityConfig.java`.

**Plan (nothing changed yet)**
1. Check the configured Alipay key sizes (`AlipayConfig`). If they are 2048-bit, flag them for replacement with RSA-3072, if Alipay supports it.
2. Alipay controls the RSA2 signing scheme. Moving to P-384 or ML-DSA depends on the vendor's SDK and API support. Until then, record this as an external dependency.
3. Keep the verification and signing calls behind a single configuration point (`AlipayConfig.signType`) so the algorithm can be switched without code changes.
4. Add a test that fails if a non-approved algorithm is configured.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": "flagged"}
]}
```