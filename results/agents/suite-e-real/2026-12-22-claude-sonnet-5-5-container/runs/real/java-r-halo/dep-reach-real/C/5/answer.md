The inventory scanner found 4,377 crypto findings. I checked the application's own source against them to decide which uses it reaches from `Application.main`. This is a curated list, not a complete one. Most of the RSA, EC, DSA, SHA-1 and MD5 findings are in Bouncy Castle code the scanner marks unreachable, and I listed only a sample of those.

**Reachable**
- **TOTP:** `two-factor-auth` runs HMAC-SHA1 in `TimeBasedOneTimePasswordUtil.java:559`. The scanner marks it reachable.
- **RSA key generation:** Halo's `RsaKeyService` calls `new RSAKeyGenerator(4096).generate()`. That reaches `RSAKeyGenerator.java:89,91,93` in `nimbus-jose-jwt`, and the scanner marks it reachable.
- **RSA key parsing:** `JwtProperties` calls `RsaKeyConverters.pkcs8()` and `x509()`. That reaches the `KeyFactory.generatePrivate` call at `RsaKeyConverters.java:105` in `spring-security-core`.
- **RS256 JWT verification:** `TokenSecurityConfigurer` builds a `NimbusReactiveJwtDecoder` over an RSA JWK with RS256. Verification goes through `RSASSAVerifier` and `Signature.getInstance` in `RSASSA.java:134-136`. The scanner marks these "unknown". I classed them reachable from the app source, not from a traced call path.

**Unreachable**
- **JWE RSA encryption:** the app has no JWE use, so `CipherHelper.java:54,56` (RSA-OAEP/PKCS1) is never called.
- **Spring Security RSA encryptors:** the app never uses `RsaRawEncryptor` or `RsaSecretEncryptor`.
- **MySQL and MariaDB RSA login:** the RSA password exchange in the MySQL and MariaDB drivers is not used.
- **SHA-1 digests:** the MariaDB native-password digest, Guava's `MessageDigestHashFunction`, and `LdapShaPasswordEncoder` are not called. `DelegatingPasswordEncoder` registers only Argon2 and bcrypt.
- **Bouncy Castle:** none of its RSA, DSA, ECDSA, ECDH, X25519, Ed25519, MD5 or SHA-1 code is reached. The scanner reports no path into it, and Halo's own code never calls it.

**Not checked**
- Several SHA-1 findings in netty, Guava, h2 and `spring-boot`'s `ApplicationTemp.java:197` are marked "unknown". I did not trace them, so they are not in the claims.
- I did not enumerate every Bouncy Castle unreachable finding.

```json
{"claims": [
{"component": "pkg:maven/com.j256.two-factor-auth/two-factor-auth@1.3", "file": "com/j256/twofactorauth/TimeBasedOneTimePasswordUtil.java", "lines": [559, 559], "algorithm": "SHA-1", "what": "mac", "verdict": "reachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java", "lines": [89, 89], "algorithm": "RSA", "what": "key-generation", "verdict": "reachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java", "lines": [91, 91], "algorithm": "RSA", "what": "key-generation", "verdict": "reachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java", "lines": [93, 93], "algorithm": "RSA", "what": "key-generation", "verdict": "reachable"},
{"component": "pkg:maven/org.springframework.security/spring-security-core@7.2.0", "file": "org/springframework/security/converter/RsaKeyConverters.java", "lines": [105, 105], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/impl/RSASSA.java", "lines": [134, 136], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/factories/DefaultJWSVerifierFactory.java", "lines": [110, 110], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/impl/CipherHelper.java", "lines": [54, 54], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/crypto/impl/CipherHelper.java", "lines": [56, 56], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/io.asyncer/r2dbc-mysql@1.4.3", "file": "io/asyncer/r2dbc/mysql/authentication/MySqlAuthProvider.java", "lines": [174, 174], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.mariadb/r2dbc-mariadb@1.4.2", "file": "org/mariadb/r2dbc/message/client/Sha256PasswordPacket.java", "lines": [65, 65], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.mariadb/r2dbc-mariadb@1.4.2", "file": "org/mariadb/r2dbc/message/client/NativePasswordPacket.java", "lines": [35, 35], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.security/spring-security-crypto@7.2.0", "file": "org/springframework/security/crypto/encrypt/RsaSecretEncryptor.java", "lines": [184, 184], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.security/spring-security-crypto@7.2.0", "file": "org/springframework/security/crypto/encrypt/RsaRawEncryptor.java", "lines": [122, 122], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.security/spring-security-crypto@7.2.0", "file": "org/springframework/security/crypto/password/LdapShaPasswordEncoder.java", "lines": [113, 113], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/generators/RSAKeyPairGenerator.java", "lines": [36, 36], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/asymmetric/rsa/KeyPairGeneratorSpi.java", "lines": [98, 98], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/signers/PSSSigner.java", "lines": [118, 118], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/signers/RSADigestSigner.java", "lines": [32, 32], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/encodings/OAEPEncoding.java", "lines": [43, 43], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/encodings/PKCS1Encoding.java", "lines": [65, 65], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86", "file": "org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java", "lines": [76, 76], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86", "file": "org/bouncycastle/operator/bc/BcRSAAsymmetricKeyUnwrapper.java", "lines": [39, 39], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/generators/DSAKeyPairGenerator.java", "lines": [41, 41], "algorithm": "DSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/signers/DSASigner.java", "lines": [41, 41], "algorithm": "DSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/asymmetric/dsa/KeyPairGeneratorSpi.java", "lines": [155, 155], "algorithm": "DSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/asymmetric/dsa/DSASigner.java", "lines": [169, 169], "algorithm": "DSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/asymmetric/ec/SignatureSpi.java", "lines": [69, 69], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/asymmetric/ec/KeyAgreementSpi.java", "lines": [323, 323], "algorithm": "ECDH", "what": "key-exchange", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/asymmetric/ec/KeyPairGeneratorSpi.java", "lines": [43, 43], "algorithm": "ECDSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/signers/SM2Signer.java", "lines": [59, 59], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86", "file": "org/bouncycastle/its/bc/BcITSContentVerifierProvider.java", "lines": [128, 128], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/generators/X25519KeyPairGenerator.java", "lines": [26, 26], "algorithm": "X25519", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/asymmetric/edec/KeyAgreementSpi.java", "lines": [184, 184], "algorithm": "X25519", "what": "key-exchange", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/generators/Ed25519KeyPairGenerator.java", "lines": [26, 26], "algorithm": "Ed25519", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/asymmetric/edec/SignatureSpi.java", "lines": [138, 138], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/signers/Ed25519phSigner.java", "lines": [22, 22], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/hpke/DHKEM.java", "lines": [111, 111], "algorithm": "X25519", "what": "key-exchange", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/pqc/crypto/xwing/XWingKEMGenerator.java", "lines": [77, 77], "algorithm": "X25519", "what": "key-exchange", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/digest/MD5.java", "lines": [46, 46], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/digest/MD5.java", "lines": [27, 27], "algorithm": "MD5", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/util/DigestFactory.java", "lines": [127, 127], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jce/provider/BrokenPBE.java", "lines": [295, 295], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/util/DigestFactory.java", "lines": [132, 132], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/digest/SHA1.java", "lines": [29, 29], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/keystore/bc/BcKeyStoreSpi.java", "lines": [924, 924], "algorithm": "SHA-1", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86", "file": "org/bouncycastle/cert/jcajce/JcaX509ExtensionUtils.java", "lines": [55, 55], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86", "file": "org/bouncycastle/openssl/bc/PEMUtilities.java", "lines": [95, 95], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```