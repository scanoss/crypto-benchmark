The inventory shows no public-key cryptography that a quantum computer breaks in this repository's Java code. It lists only four findings, and none is RSA, ECDSA, DH, ECDH or any other public-key algorithm:

- **bcrypt password hashing:** `mall-demo/.../SecurityConfig.java:41` and `mall-security/.../CommonSecurityConfig.java:21`. This is a password hash, which Shor's algorithm doesn't break.
- **HMAC-SHA256 JWT signing and verification:** `mall-security/.../JwtTokenUtil.java:53` and `:62`. This is symmetric. Grover's algorithm only weakens it slightly, and a 256-bit hash is still adequate.

So nothing here needs migrating to post-quantum algorithms. This covers only what the scanner detected. It doesn't show TLS settings or keys held in configuration, so I can't speak to those.

```json
{"claims": []}
```