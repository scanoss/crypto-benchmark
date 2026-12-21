I found no use of quantum-breakable public-key cryptography in this repository's Java code, so there is nothing to migrate.

- **Inventory scan:** the scanner reported only two cryptographic calls. Both are `new BCryptPasswordEncoder()`, in `mall-demo/.../SecurityConfig.java` line 41 and `mall-security/.../CommonSecurityConfig.java` line 21. bcrypt is a password hash, not public-key cryptography, and a quantum computer doesn't break it in the way it breaks RSA or elliptic curves.
- **Text search:** I searched the Java files for RSA, key-pair generation, signatures, key agreement, ECDSA, JWT, TLS contexts, certificates, ciphers and HS256/RS256. The only match was `AlipayConfig.java` line 56, `signType = "RSA2"`. That is a configuration string, not a call that signs or verifies anything, so I did not count it as a use.

This covers only calls in the project's own Java source. If the Alipay SDK uses that `RSA2` setting to sign requests, the RSA operation happens inside the SDK, not in this code. I did not check that.

```json
{"claims": []}
```