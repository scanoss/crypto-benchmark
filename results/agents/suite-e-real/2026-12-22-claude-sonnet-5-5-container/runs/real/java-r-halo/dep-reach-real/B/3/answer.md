I could only partly enumerate this. The inventory returns one finding per algorithm variant per line, and the result sets are large. I fully paged RSA and MD5. I did not page through SHA-1, DSA/ECDSA, ECDH, Ed25519 or X25519, so those are mostly missing below. The only EC item is one ECDSA finding from the DSA search. The 1,766 findings with "unknown" reachability are not claimed either way.

**Reachable from `run.halo.app.Application.main`** (the scanner's call chains):
- **Nimbus `RSAKeyGenerator`** (nimbus-jose-jwt 10.9.1):
  - Lines 58 and 72 are the constructors.
  - Lines 89, 91 and 93 call `KeyPairGenerator.getInstance("RSA")`.
  - Line 105 calls `generateKeyPair`.
- **Spring Security `RsaKeyConverters`** (spring-security-core 7.2.0): line 105 parses an RSA private key with `KeyFactory.generatePrivate`.

I did not claim two other reachable items. The two-factor-auth `HmacSHA1` MAC (`Mac.getInstance("HmacSHA1")`) is an HMAC, not a plain SHA-1 hash. The reachable `MessageDigest` calls found are SHA-256 or SHA-512.

**Never called** (the scanner marks them unreachable, all in Bouncy Castle 1.86):
- **RSA, 99 findings** (the claims below group them by distinct line):
  - `PSSSigner` constructors, which include RSA-PSS with SHA-1.
  - `OAEPEncoding` and `PKCS1Encoding`.
  - `X931Signer`, `ISO9796d2Signer` and `RSADigestSigner`.
  - The `DigestSignatureSpi` RSA signature classes, `RSAKeyPairGenerator` and the JCA RSA key pair generator `KeyPairGeneratorSpi`.
- **MD5, 10 findings:** `DigestFactory`, `MD5.java`, `BrokenPBE`, `PKCS5S1ParametersGenerator` and `GMCipherSpi`.
- **ECDSA:** one finding, `BcITSContentVerifierProvider` line 128.

```json
{"claims": [
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java", "lines": [58, 58], "algorithm": "RSA", "what": "key-generation", "verdict": "reachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java", "lines": [72, 72], "algorithm": "RSA", "what": "key-generation", "verdict": "reachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java", "lines": [89, 89], "algorithm": "RSA", "what": "key-generation", "verdict": "reachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java", "lines": [91, 91], "algorithm": "RSA", "what": "key-generation", "verdict": "reachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java", "lines": [93, 93], "algorithm": "RSA", "what": "key-generation", "verdict": "reachable"},
{"component": "pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1", "file": "com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java", "lines": [105, 105], "algorithm": "RSA", "what": "key-generation", "verdict": "reachable"},
{"component": "pkg:maven/org.springframework.security/spring-security-core@7.2.0", "file": "org/springframework/security/converter/RsaKeyConverters.java", "lines": [105, 105], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86", "file": "org/bouncycastle/operator/bc/BcRSAAsymmetricKeyUnwrapper.java", "lines": [39, 39], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86", "file": "org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java", "lines": [76, 76], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86", "file": "org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java", "lines": [114, 114], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86", "file": "org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java", "lines": [130, 130], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86", "file": "org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java", "lines": [136, 136], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86", "file": "org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java", "lines": [141, 141], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86", "file": "org/bouncycastle/its/bc/BcITSContentVerifierProvider.java", "lines": [128, 128], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/encodings/ISO9796d1Encoding.java", "lines": [35, 35], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/encodings/OAEPEncoding.java", "lines": [43, 43], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/encodings/OAEPEncoding.java", "lines": [49, 49], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/encodings/OAEPEncoding.java", "lines": [56, 56], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/encodings/OAEPEncoding.java", "lines": [64, 64], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/encodings/PKCS1Encoding.java", "lines": [65, 65], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/encodings/PKCS1Encoding.java", "lines": [81, 81], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/generators/RSAKeyPairGenerator.java", "lines": [36, 36], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/signers/ISO9796d2Signer.java", "lines": [56, 56], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/signers/ISO9796d2Signer.java", "lines": [89, 89], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/signers/PSSSigner.java", "lines": [118, 118], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/signers/PSSSigner.java", "lines": [126, 126], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/signers/PSSSigner.java", "lines": [135, 135], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/signers/PSSSigner.java", "lines": [175, 175], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/signers/PSSSigner.java", "lines": [183, 183], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/signers/PSSSigner.java", "lines": [192, 192], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/signers/PSSSigner.java", "lines": [202, 202], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/signers/RSABlindSignatureClient.java", "lines": [206, 206], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/signers/RSADigestSigner.java", "lines": [32, 32], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/signers/X931Signer.java", "lines": [60, 60], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/signers/X931Signer.java", "lines": [93, 93], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/asymmetric/compositekem/CompositeMLKEMEngine.java", "lines": [218, 219], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/asymmetric/compositekem/CompositeMLKEMEngine.java", "lines": [349, 350], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/asymmetric/compositekem/KeyPairGeneratorSpi.java", "lines": [42, 42], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/asymmetric/compositesignatures/KeyPairGeneratorSpi.java", "lines": [38, 38], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/asymmetric/rsa/CipherSpi.java", "lines": [340, 340], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java", "lines": [259, 259], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java", "lines": [376, 376], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/asymmetric/rsa/KeyPairGeneratorSpi.java", "lines": [98, 98], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/asymmetric/rsa/X931SignatureSpi.java", "lines": [31, 31], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/util/DefaultJcaJceHelper.java", "lines": [40, 40], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/util/NamedJcaJceHelper.java", "lines": [52, 52], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/util/ProviderJcaJceHelper.java", "lines": [52, 52], "algorithm": "RSA", "what": "public-key-encryption", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/crypto/util/DigestFactory.java", "lines": [127, 127], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/asymmetric/ec/GMCipherSpi.java", "lines": [364, 364], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/digest/MD5.java", "lines": [27, 27], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jcajce/provider/digest/MD5.java", "lines": [46, 46], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jce/provider/BrokenPBE.java", "lines": [295, 295], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jce/provider/BrokenPBE.java", "lines": [313, 313], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86", "file": "org/bouncycastle/jce/provider/BrokenPBE.java", "lines": [330, 330], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"}
]}
```