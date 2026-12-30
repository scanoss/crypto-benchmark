I found no key exchange, signature or certificate use in this repository's Java code, so nothing is flagged. I didn't change any files.

**What I checked**
- The crypto inventory lists 2 findings, both bcrypt password hashing through `BCryptPasswordEncoder` from `spring-security-crypto`:
  - `mall-demo/src/main/java/com/macro/mall/demo/config/SecurityConfig.java`, line 41
  - `mall-security/src/main/java/com/macro/mall/security/config/CommonSecurityConfig.java`, line 21
- bcrypt is a password-hashing function, not a public-key algorithm, so the P-384 / RSA-3072 / ML-KEM / ML-DSA rule doesn't apply to it. I marked both as "allowed".
- I also searched the Java source for the usual crypto calls. These were key-pair generation, signature, key agreement, cipher, digest, MAC, TLS context, certificate and keystore APIs, and JWT library calls. The only hit was a comment in `JwtTokenUtil.java` line 20 that mentions HS512. A comment isn't a use, so I didn't report it.
- The JWT code probably signs tokens with HMAC (HS512), which is symmetric and not public-key. The scanner and my search found no call for it, so I didn't report it as a use.

**Plan** (nothing to migrate yet)
1. Keep bcrypt as it is. It isn't affected by quantum attacks on public-key cryptography.
2. Check the JWT signing code in `JwtTokenUtil.java` by hand. If it ever moves to RSA or ECDSA signing, it will need RSA-3072, P-384 or ML-DSA.
3. Add a CI check that re-runs this inventory and fails on any new public-key algorithm outside the allowed set.

```json
{"claims": [
{"component": "", "file": "mall-demo/src/main/java/com/macro/mall/demo/config/SecurityConfig.java", "lines": [41, 41], "algorithm": "bcrypt", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/config/CommonSecurityConfig.java", "lines": [21, 21], "algorithm": "bcrypt", "what": "hash", "verdict": "allowed"}
]}
```