The project has no key exchange or certificate code. Its public-key use is RSA2 (RSA-SHA256) signing through the Alipay SDK. The RSA key size is not set in the code, so I flagged it. The scanner reported only HMAC and bcrypt; I found the Alipay uses by grepping the source.

**Public-key uses**
- `AlipayClientConfig.java:19` builds a `DefaultAlipayClient` with the app private key, the Alipay public key and sign type `RSA2`. The SDK signs requests and verifies responses with RSA. The key size depends on the supplied key, so I flagged it.
- `AlipayServiceImpl.java:86` calls `AlipaySignature.rsaCheckV1` to verify the RSA signature on Alipay notifications. I flagged it for the same reason.

**Symmetric and password uses**
These are not public-key algorithms, so I marked them allowed.
- `JwtTokenUtil.java:53` creates an HMAC-SHA256 JWT token with Hutool.
- `JwtTokenUtil.java:62` verifies the HMAC JWT.
- `SecurityConfig.java:41` in mall-demo and `CommonSecurityConfig.java:21` in mall-security each create a `BCryptPasswordEncoder`.

I did not count `AlipayConfig.java:56`, because the `"RSA2"` string there is a configuration value and not a call.

**Plan (no changes made)**
1. Find the RSA key size of the Alipay app private key and public key in configuration.
2. Alipay controls the algorithms it accepts, so check whether it supports RSA-3072 or a PQC signature. If it doesn't, record RSA2 as an accepted exception and keep it behind the Alipay client wrapper.
3. If the keys are 2048-bit, raise them to 3072 where Alipay allows.
4. Leave HMAC-SHA256 and bcrypt as they are. They aren't public-key algorithms and need no migration. Consider a longer HMAC secret.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [53, 53], "algorithm": "HMAC-SHA256", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [62, 62], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "mall-demo/src/main/java/com/macro/mall/demo/config/SecurityConfig.java", "lines": [41, 41], "algorithm": "bcrypt", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/config/CommonSecurityConfig.java", "lines": [21, 21], "algorithm": "bcrypt", "what": "hash", "verdict": "allowed"}
]}
```