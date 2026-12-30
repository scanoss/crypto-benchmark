I found no key exchange, signatures or certificates in this repository, so I flagged nothing. The only crypto the scanner and my source search turned up is symmetric or password hashing, which the public-key rule doesn't cover.

**Inventory (project code only, nothing from dependencies):**
- **bcrypt password hashing:** `BCryptPasswordEncoder` is created in `mall-demo/.../demo/config/SecurityConfig.java:41` and `mall-security/.../security/config/CommonSecurityConfig.java:21`. It's a password hash, not a public-key algorithm, so I listed it as "allowed".
- **HMAC-SHA256 JWT signing:** `JWTUtil.createToken` in `mall-security/.../util/JwtTokenUtil.java:53`. It uses a shared secret, not a public-key signature. Allowed.
- **HMAC JWT verification:** `JWTUtil.verify` in the same file at line 62. Allowed.
- **Not reported:** `AlipayConfig.java:56` sets `signType = "RSA2"`. That is a configuration string, not a cryptographic call, so I left it out. If the Alipay SDK uses it to sign requests, that RSA use happens in the SDK. It would need review before the migration.

I didn't find any `KeyPairGenerator`, `Signature`, `KeyAgreement`, `CertificateFactory`, `KeyStore`, `SSLContext` or RSA/EC calls in the Java source.

**Plan (no changes made):**
1. Nothing needs migrating now, because the project has no public-key algorithm to replace.
2. Confirm how the Alipay integration signs requests. If it uses RSA2 (RSA-2048 with SHA-256), it falls outside the RSA-3072 allowance. Moving to a larger key or a post-quantum scheme depends on what Alipay supports.
3. Keep the JWT scheme as HMAC. Check that the signing secret is at least 256 bits, which is enough against quantum attacks.
4. Re-run this audit after any change that adds TLS, certificates or asymmetric JWT algorithms (RS256 or ES256).

```json
{"claims": [
{"component": "", "file": "mall-demo/src/main/java/com/macro/mall/demo/config/SecurityConfig.java", "lines": [41, 41], "algorithm": "bcrypt", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/config/CommonSecurityConfig.java", "lines": [21, 21], "algorithm": "bcrypt", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [53, 53], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [62, 62], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"}
]}
```