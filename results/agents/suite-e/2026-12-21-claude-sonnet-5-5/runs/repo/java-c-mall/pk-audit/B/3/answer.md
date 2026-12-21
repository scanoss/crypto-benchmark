The inventory has no key exchange, signature or certificate uses, so nothing is flagged. It has two findings, both bcrypt password hashing. Bcrypt is not a public-key algorithm, so I marked both as allowed.

**Findings**
- `mall-demo/src/main/java/com/macro/mall/demo/config/SecurityConfig.java:41` creates a `BCryptPasswordEncoder` (cost 10).
- `mall-security/src/main/java/com/macro/mall/security/config/CommonSecurityConfig.java:21` creates a `BCryptPasswordEncoder` (cost 10).

**Plan**
No changes are needed for the post-quantum migration. I haven't changed any files.
1. Leave the two bcrypt encoders as they are. Bcrypt is a password hash, and the inventory reports its post-quantum status as not applicable.
2. The scan covered only calls the scanner detected. If the project uses JWT signing or TLS, I haven't seen it, so it is not in this inventory. I'd check that separately, for example for JWT signing keys or TLS settings in configuration files, which are outside the scope of this scan.

```json
{"claims": [
{"component": "", "file": "mall-demo/src/main/java/com/macro/mall/demo/config/SecurityConfig.java", "lines": [41, 41], "algorithm": "bcrypt", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/config/CommonSecurityConfig.java", "lines": [21, 21], "algorithm": "bcrypt", "what": "hash", "verdict": "allowed"}
]}
```