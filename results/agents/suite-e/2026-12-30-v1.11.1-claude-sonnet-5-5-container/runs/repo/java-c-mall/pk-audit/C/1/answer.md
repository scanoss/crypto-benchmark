This repository has no key exchange, signature or certificate code, so nothing is flagged. The scanner found 4 cryptographic uses in the project's Java code, and none is a public-key algorithm. I also grepped the `.java` files for key-pair generation, `Signature`, `KeyAgreement`, `Cipher`, `CertificateFactory`, `SSLContext`, `MessageDigest`, `KeyStore`, RSA and ECDSA. The grep found no other uses.

**Inventory**

| Location | Use | Algorithm | Verdict |
|---|---|---|---|
| `mall-demo/.../config/SecurityConfig.java:41` | `new BCryptPasswordEncoder()` for password hashing | bcrypt | allowed |
| `mall-security/.../config/CommonSecurityConfig.java:21` | `new BCryptPasswordEncoder()` for password hashing | bcrypt | allowed |
| `mall-security/.../util/JwtTokenUtil.java:53` | `JWTUtil.createToken` signs a JWT with a shared secret | HMAC-SHA256 | allowed |
| `mall-security/.../util/JwtTokenUtil.java:62` | `JWTUtil.verify` checks a JWT with a shared secret | HMAC | allowed |

- **Allowed:** bcrypt and HMAC are symmetric or password-hashing primitives, not public-key algorithms. A quantum attacker does not break them the way it breaks RSA or elliptic curves. I marked them "allowed" because the flag rule covers only public-key algorithms.
- **Alipay RSA2:** `mall-portal/.../AlipayConfig.java:56` sets `signType = "RSA2"`. That is a configuration string, not a call, so it is not a use and I did not claim it. The Alipay SDK may do RSA signing with it. That code is outside this project's source. Its key size is not visible here.

**Plan (no files changed)**
1. Nothing needs migrating to P-384, RSA-3072, ML-KEM or ML-DSA.
2. Check how the Alipay SDK uses "RSA2". It is normally RSA-2048 with SHA-256, which would fall short of RSA-3072. The Alipay platform sets this, so it may not be changeable on our side.
3. Keep HMAC-SHA256 for the JWTs, and make sure the signing secret is at least 256 bits.
4. Re-run the inventory after any dependency change that adds TLS, certificates or signing.

```json
{"claims": [
{"component": "", "file": "mall-demo/src/main/java/com/macro/mall/demo/config/SecurityConfig.java", "lines": [41, 41], "algorithm": "bcrypt", "what": "other", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/config/CommonSecurityConfig.java", "lines": [21, 21], "algorithm": "bcrypt", "what": "other", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [53, 53], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [62, 62], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"}
]}
```