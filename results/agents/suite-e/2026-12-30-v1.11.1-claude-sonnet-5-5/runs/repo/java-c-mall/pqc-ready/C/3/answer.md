I found no use of quantum-vulnerable public-key cryptography in this repository, so there is nothing to migrate.

- **Inventory:** The scanner found 4 cryptographic uses, all in the project's own code. They are HMAC, HMAC-SHA256 and two bcrypt (password hashing) uses. None is public-key cryptography, and the scanner marks all four as not applicable to post-quantum status.
- **Source search:** I searched the Java files for RSA, ECDSA, DH, key-pair generation, key agreement, `Cipher`, `SSLContext`, X.509 and `KeyFactory`. None of these is called.
- **JWT:** `JwtTokenUtil` uses Hutool `JWTUtil` with HS512, which is an HMAC. It is symmetric, so I did not count it.
- **Alipay:** `AlipayConfig.java:56` sets `signType = "RSA2"`. That is a configuration string, not a call that signs or verifies. The Alipay SDK would perform the RSA signing, but I didn't see that call in this code, so I did not report it. If you integrate the Alipay SDK, check how it signs payments, because RSA there would be exposed.

```json
{"claims": []}
```