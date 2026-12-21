**Audit result:** I found no public-key cryptography in this project, so nothing is flagged. The inventory scanner reported two findings. A grep of the Java source for key generation, signatures, key agreement, ciphers, digests, certificates, TLS, keystores and MACs found nothing else.

**Inventory**
- **Key exchange:** none.
- **Signatures:** none. `AlipayConfig.java:56` has `signType = "RSA2"`, but that is a configuration string, not a call that performs a cryptographic operation. I did not report it as a use.
- **Certificates:** none.
- **Other crypto:** two uses of `new BCryptPasswordEncoder()`, a password hash, not a public-key algorithm. They are at `mall-demo/.../SecurityConfig.java:41` and `mall-security/.../CommonSecurityConfig.java:21`. I marked both "allowed" because they fall outside the public-key rule.

**Plan** (nothing has been changed)
1. Keep bcrypt as it is. It isn't affected by quantum attacks on public-key algorithms.
2. Check whether the Alipay integration signs requests with RSA2 (RSA-SHA256) through the Alipay SDK. If it does, that use is outside this project's source. The key size would then need checking, since only RSA-3072 is allowed. Alipay's service decides what it accepts.
3. Add a CI check that flags any new `KeyPairGenerator`, `Signature` or `KeyAgreement` use that isn't P-384, RSA-3072, ML-KEM or ML-DSA.

```json
{"claims": [
{"component": "", "file": "mall-demo/src/main/java/com/macro/mall/demo/config/SecurityConfig.java", "lines": [41, 41], "algorithm": "bcrypt", "what": "other", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/config/CommonSecurityConfig.java", "lines": [21, 21], "algorithm": "bcrypt", "what": "other", "verdict": "allowed"}
]}
```