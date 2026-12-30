I found three kinds of cryptographic use in the project's own Java code. Two are RSA calls and one is an HMAC call. I changed no files.

**Inventory**
- **Alipay signing (RSA, flagged).** `AlipayClientConfig.java:19` builds a `DefaultAlipayClient` with the app private key, the Alipay public key and `signType` "RSA2". "RSA2" means RSA with SHA-256. The key size isn't visible in the code. It comes from configuration, so I can't confirm it is RSA-3072. I treat it as not matching the allowed list.
- **Alipay callback verification (RSA, flagged).** `AlipayServiceImpl.java:86` calls `AlipaySignature.rsaCheckV1` with the same RSA2 setting.
- **JWT signing and verification (HMAC, allowed).** `JwtTokenUtil.java:53` and `:62` use Hutool `JWTUtil.createToken` and `verify` with a shared secret. This is symmetric, so it is not a public-key algorithm. The class comment says HS512, but the call doesn't set the algorithm, so the actual one is unconfirmed.
- **BCrypt password hashing.** `BCryptPasswordEncoder` is only instantiated in `SecurityConfig.java:41` and `CommonSecurityConfig.java:21`. I did not list it as a use, because no hashing or matching call appears in those lines.
- **Not found.** I found no key exchange, certificate, TLS or SSH code.

**Plan (nothing changed yet)**
1. Confirm the size of the Alipay RSA keys in the configuration. Alipay's gateway dictates the algorithm, so check whether it supports anything other than RSA2. If it doesn't, record this as an external dependency and plan to migrate when Alipay does.
2. Check which algorithm `JWTUtil` actually uses. Set it explicitly (HS512), and make sure the secret is long enough.
3. Leave HMAC and BCrypt as they are. They are symmetric, so a quantum computer weakens them less.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [53, 53], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [62, 62], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"}
]}
```