I found no use of quantum-vulnerable public-key cryptography in this repository's Java source, so there is nothing to migrate. I checked this two ways: the crypto inventory, which lists 4 findings, and a source search for public-key APIs.

The four findings are all symmetric or password-hashing uses:
- **bcrypt password hashing:** `SecurityConfig.java:41` in mall-demo and `CommonSecurityConfig.java:21` in mall-security. Quantum computers don't break it.
- **HMAC-SHA256 JWT signing and verification:** `JwtTokenUtil.java:53` and `:62`. This is a shared-secret MAC, not a public-key signature, so it isn't broken either.

The source search covered `KeyPairGenerator`, `Signature.getInstance`, `Cipher.getInstance`, `KeyAgreement`, `KeyFactory`, `SSLContext`, X509, RSA and ECDSA. It matched only one line, `AlipayConfig.java:56`, which sets `signType = "RSA2"`. That is a configuration string, not a call that performs a cryptographic operation, so I haven't reported it as a use. The Alipay SDK may do RSA signing internally, but that code is outside this repository's own source and I didn't see it.

The scan covers only the project's own code. TLS configured outside the Java source, such as in a server or proxy, isn't visible to it.

```json
{"claims": []}
```