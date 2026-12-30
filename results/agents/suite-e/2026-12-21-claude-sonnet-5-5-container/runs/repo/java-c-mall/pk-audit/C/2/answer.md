**Findings**

The project has no key exchange, certificate handling or TLS context in its own Java code. I found two uses that matter here.

- **Alipay signature check:** `AlipayServiceImpl.java:86` calls `AlipaySignature.rsaCheckV1(...)`. The sign type is `"RSA2"`, set in `AlipayConfig.java:56`. That means RSA with SHA-256. The key size isn't set in the code, because the Alipay public key is supplied through configuration. Alipay RSA2 keys are normally 2048-bit, so I flagged it. It is not RSA-3072, ML-KEM or ML-DSA. I haven't confirmed the key size.
- **bcrypt password hashing:** `new BCryptPasswordEncoder()` appears at `SecurityConfig.java:41` in `mall-demo` and at `CommonSecurityConfig.java:21` in `mall-security`. This is a password hash, not a public-key algorithm, so the policy doesn't apply and I left it out of the claims.

The inventory scanner reported only the two bcrypt findings and missed the Alipay call. I found that one with a text search. A search for other crypto APIs (`KeyPairGenerator`, `Signature`, `Cipher`, `MessageDigest`, `KeyAgreement`, `SSLContext`, `X509`, JWT libraries) found nothing else.

**Plan (nothing changed yet)**
1. Find out the size of the Alipay public key that is configured. Alipay controls the signing algorithm, so the project can't switch it alone.
2. If Alipay offers no RSA-3072 or post-quantum option, record this as an accepted external dependency and check again when Alipay supports one.
3. Leave bcrypt as it is. Optionally review the work factor, which is 10 by default.
4. Add a check to CI that scans for new public-key uses.

```json
{"claims": [{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "flagged"}]}
```