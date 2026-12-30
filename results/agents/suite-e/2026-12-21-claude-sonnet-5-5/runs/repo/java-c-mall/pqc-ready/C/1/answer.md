The repository has no quantum-vulnerable public-key use that I could find, so there is nothing to migrate.

- **Inventory:** the scanner found two uses, both bcrypt password hashing. Bcrypt is not public-key cryptography, and a quantum computer doesn't break it in the way it breaks RSA or elliptic curves.
- **Source search:** I searched the Java files for RSA, key-pair generation, signatures, key agreement, ciphers, ECDSA and TLS contexts. I found no calls to any of them.
- **JWT:** `JwtTokenUtil.java` uses Hutool's `JWTUtil` with a shared signing key. Its header comment says HS512, which is an HMAC, so it is not public-key.
- **Alipay:** `AlipayConfig.java:56` sets `signType = "RSA2"`. That is a configuration value, not a call that performs a cryptographic operation, so I didn't count it as a use. The RSA signing itself would happen inside the Alipay SDK, which I didn't inspect. You may want to check it separately.

```json
{"claims": []}
```