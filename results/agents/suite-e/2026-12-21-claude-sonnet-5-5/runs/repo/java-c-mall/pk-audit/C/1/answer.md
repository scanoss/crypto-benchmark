I found no key exchange, signatures, certificates or other public-key cryptography in this repository's Java source. So nothing is flagged, and the plan below has nothing to change.

**Inventory.** The scanner reported 2 findings, both reachable. Both are `BCryptPasswordEncoder` instantiations, which is bcrypt password hashing. I searched the Java files for the usual crypto APIs and found only those two calls. The APIs I searched for were `KeyPairGenerator`, `Signature`, `KeyAgreement`, `Cipher`, `MessageDigest`, X509, `KeyStore`, `SSLContext`, `Mac`, `KeyFactory`, `SecretKeyFactory`, JWT libraries and `DigestUtils`.
- `mall-demo/src/main/java/com/macro/mall/demo/config/SecurityConfig.java`, line 41.
- `mall-security/src/main/java/com/macro/mall/security/config/CommonSecurityConfig.java`, line 21.

**Flags.** Bcrypt is a password hash, not a public-key algorithm, so the "not P-384, RSA-3072, ML-KEM or ML-DSA" rule doesn't apply to it. I marked both claims "allowed". A quantum computer doesn't break bcrypt the way it breaks public-key schemes, so it needs no post-quantum migration.

**Plan.** I changed no files.
1. No migration work is needed for the current code.
2. Keep the check in CI: flag any new `KeyPairGenerator`, `Signature`, `KeyAgreement` or TLS/X509 use unless it is P-384, RSA-3072, ML-KEM or ML-DSA.
3. TLS and JWT signing might be configured outside the Java source, for example in application properties or at a gateway. This audit didn't cover that, so check it separately.

```json
{"claims": [
{"component": "", "file": "mall-demo/src/main/java/com/macro/mall/demo/config/SecurityConfig.java", "lines": [41, 41], "algorithm": "bcrypt", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "mall-security/src/main/java/com/macro/mall/security/config/CommonSecurityConfig.java", "lines": [21, 21], "algorithm": "bcrypt", "what": "hash", "verdict": "allowed"}
]}
```