I found two public-key uses in this repository, and I flagged both. The only other signing code is a symmetric JWT. This is an audit only, so I changed no files. There are no key-exchange or certificate uses in the Java source.

**Inventory**
- **Alipay client** (`AlipayClientConfig.java:19`): `DefaultAlipayClient` is built with the app private key, the Alipay public key and `signType` "RSA2" (set in `AlipayConfig.java:56`). Alipay's SDK signs requests with RSA-SHA256. The key size is configuration and I couldn't see it in the code, so I can't show it is RSA-3072. **Flagged.**
- **Alipay callback verification** (`AlipayServiceImpl.java:86`): `AlipaySignature.rsaCheckV1` checks the RSA signature on Alipay notifications. **Flagged**, for the same reason.
- **JWT signing and verification** (`JwtTokenUtil.java:53` and `:62`): Hutool `JWTUtil` signs and verifies with HMAC-SHA512. This is symmetric, not public-key, so **allowed**. I listed it only because it is signing code.
- **BCrypt password encoders:** these are password hashing, not public-key use, so I left them out.

**Plan** (nothing is changed yet)
1. Confirm which RSA key size the Alipay app and public keys use. Alipay's gateway sets the supported algorithms and sizes, so migration depends on whether it offers anything beyond RSA2.
2. If Alipay only supports RSA2, record that as an external constraint and wait for Alipay support for ML-DSA or P-384. Keep the integration isolated in `AlipayClientConfig` and `AlipayServiceImpl`.
3. Leave the JWT HMAC-SHA512 as it is. Its secret is symmetric, so it is not a quantum-vulnerable public-key use.

```json
{"claims": [
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/config/AlipayClientConfig.java", "lines": [19, 19], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [53, 53], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/util/JwtTokenUtil.java", "lines": [62, 62], "algorithm": "HMAC", "what": "mac", "verdict": "allowed"}
]}
```