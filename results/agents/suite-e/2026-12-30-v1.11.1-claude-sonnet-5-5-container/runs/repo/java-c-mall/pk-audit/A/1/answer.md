I found one public-key use in the project's Java source. It is flagged.

- **Alipay payment callback signature check:** `AlipayServiceImpl.java`, line 86, calls `AlipaySignature.rsaCheckV1(...)`. This verifies an RSA signature with Alipay's public key. The code doesn't fix the key size. The sign type and key come from configuration, so I can't confirm RSA-3072. Under your rule, plain RSA is flagged.

The project has no key exchange, no certificate handling and no TLS or SSH setup in its own source. I also found no direct JCA calls (`KeyPairGenerator`, `Signature.getInstance` and similar).

The other crypto I saw is out of scope, because it isn't public-key:
- **Password hashing:** `BCryptPasswordEncoder` in `CommonSecurityConfig.java` and the demo `SecurityConfig.java`.
- **JWT:** `JwtTokenUtil.java` mentions HMAC-SHA512 only in a comment, and I found no call. It isn't a use.

**Plan (nothing changed yet):**
1. Check the Alipay config (`alipayConfig`) for the `signType` value and the key length of `alipayPublicKey`.
2. Alipay's gateway sets the algorithm, not this project. Look into whether Alipay supports anything stronger than RSA2 (RSA-2048 with SHA-256) for these callbacks. If it doesn't, record that this use stays flagged until Alipay migrates.
3. Add a re-audit check for any new use of RSA, ECDSA, ECDH or Ed25519 that isn't P-384, RSA-3072, ML-KEM or ML-DSA.

```json
{"claims": [{"component": "", "file": "mall-portal/src/main/java/com/macro/mall/portal/service/impl/AlipayServiceImpl.java", "lines": [86, 86], "algorithm": "RSA", "what": "signature", "verdict": "flagged"}]}
```