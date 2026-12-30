The inventory shows no public-key cryptography that a quantum computer breaks in this repository, so there is nothing to list with a file and line. The scanner found only four cryptographic uses in the project's own code, and all four are symmetric or password-hashing primitives:

- **bcrypt password hashing:** `BCryptPasswordEncoder` is created at `mall-demo/.../config/SecurityConfig.java:41` and `mall-security/.../config/CommonSecurityConfig.java:21`. Bcrypt is a password-hashing function, not public-key cryptography. Grover's algorithm gives only a modest speedup against it.
- **HMAC-SHA256 JWT signing and verification:** `JwtTokenUtil.java:53` creates the token with `JWTUtil.createToken`, and line 62 checks it with `JWTUtil.verify`. HMAC is a symmetric MAC, so Shor's algorithm doesn't break it. A 256-bit key leaves an adequate margin.

The scanner found no RSA, ECDSA, ECDH, DH, DSA or Ed25519 use, and no certificates or TLS/SSH setup. It marks all four findings as not applicable for post-quantum status.

This is only what the scanner saw. TLS settings in configuration files, or a TLS terminator in front of the app, are outside this inventory. Neither is a use in the Java code. Based on the Java code, the repository has nothing that needs migrating to post-quantum algorithms.

```json
{"claims": []}
```