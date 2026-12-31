Only a few uses are clearly reachable from `run.halo.app.Application`. All of them are RSA, in nimbus-jose-jwt and spring-security-core. I did not trace every dependency. The inventory lists about 4,300 dependency findings, most of them in BouncyCastle (bcprov, bcpkix). I read only the nimbus-jose-jwt, spring-security and two-factor-auth sources, plus a grep of postgresql, so the unreachable list below is a sample, not a full list. I did not check BouncyCastle, netty or the other dependencies for MD5, SHA-1, DSA or EC uses.

**Reachable**
- **RSA key generation:** `RsaKeyService.afterPropertiesSet` calls `getRsaKeyPairOrCreate`, which runs `new RSAKeyGenerator(4096).generate()`. That reaches `KeyPairGenerator.getInstance("RSA")` in `RSAKeyGenerator.java` (lines 89–93).
- **RSA key parsing:** `RsaKeyService` calls `rsaKey.toRSAPublicKey()` and `toRSAPrivateKey()`, which reach `KeyFactory.getInstance("RSA")` in `RSAKey.java` (lines 2811 and 2899).
- **RSA signature verification:** `TokenSecurityConfigurer` builds a JWT decoder with `withJwkSource`. The app's JWK is RS256, so verifying a bearer token goes through `RSASSA.getSignerAndVerifier` and `Signature.getInstance` (`RSASSA.java` lines 134–136). This path runs only when a bearer token is verified.
- **RSA key parsing from config:** `JwtProperties` calls `RsaKeyConverters.x509()` and `pkcs8()`. That reaches `KeyFactory.getInstance("RSA")` in `RsaKeyConverters.java` line 154. This runs only when the JWT key properties are set.

**Unreachable (sampled)**
- I found no app call into the nimbus EC key generator, ECDH encrypt, or ECDSA signing. I did not trace the app's calls into ECDSA verification. These are `ECKeyGenerator`, `ECDHEncrypter`, `ECDH1PUEncrypter` and `ECDSA`.
- I found no app call into RSA1_5 decryption. The app's own RSA decryption is its own code, which the question excludes.
- `X509CertUtils` computes a SHA-1 certificate thumbprint, and nothing in the app calls it.
- The two-factor-auth HMAC-SHA1 (`TimeBasedOneTimePasswordUtil.java` line 559) is reachable but is not a plain SHA-1 hash. I left it out as an HMAC use.

```json
{"claims": [
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java", "lines": [89, 93], "algorithm": "RSA", "what": "key-generation", "verdict": "reachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/RSAKey.java", "lines": [2811, 2811], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/RSAKey.java", "lines": [2899, 2899], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/impl/RSASSA.java", "lines": [134, 136], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "pkg:maven/org.springframework.security/spring-security-core@7.2.0", "file": "org/springframework/security/converter/RsaKeyConverters.java", "lines": [154, 154], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/gen/ECKeyGenerator.java", "lines": [79, 83], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/ECDHEncrypter.java", "lines": [255, 257], "algorithm": "ECDH", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/ECDH1PUEncrypter.java", "lines": [265, 267], "algorithm": "ECDH", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/impl/ECDH.java", "lines": [167, 169], "algorithm": "ECDH", "what": "key-exchange", "verdict": "unreachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/impl/ECDSA.java", "lines": [128, 130], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/impl/RSA1_5.java", "lines": [61, 61], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/impl/RSA1_5.java", "lines": [96, 96], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/util/X509CertUtils.java", "lines": [280, 280], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/PEMEncodedKeyParser.java", "lines": [146, 146], "algorithm": "RSA", "what": "key", "verdict": "unreachable"}
]}
```