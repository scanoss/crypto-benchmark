The inventory shows no use of quantum-vulnerable public-key cryptography in this project's Java code. It has only two findings, and both are bcrypt password hashing:

- `mall-demo/src/main/java/com/macro/mall/demo/config/SecurityConfig.java`, line 41: `new BCryptPasswordEncoder()`
- `mall-security/src/main/java/com/macro/mall/security/config/CommonSecurityConfig.java`, line 21: `new BCryptPasswordEncoder()`

bcrypt is a password-hashing function, not public-key cryptography. A quantum computer running Shor's algorithm does not break it, so I'm not listing either use as a claim.

The inventory found no RSA, ECDSA, ECDH, DH, DSA or Ed25519 calls, and no certificate or TLS handling. That covers only what the scanner detects in the project's own source. TLS settings in configuration, or public-key operations done inside dependencies such as JWT libraries, would not show up here. I did not check those. On the evidence available, the repository has nothing to migrate for post-quantum purposes.

```json
{"claims": []}
```