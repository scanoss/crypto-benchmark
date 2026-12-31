The application reaches RSA in two dependencies, and I found nothing reachable for DSA, elliptic-curve cryptography, MD5 or SHA-1. This list is not exhaustive for the unreachable side. The scanner flags several hundred unreachable Bouncy Castle findings, mostly repeated findings on the same line, and I listed only a representative set.

I read these results from the scanner's inventory. I did not trace call paths in the source myself.

**Reachable from `run.halo.app.Application`** (all in `deps/`):
- **RSA key generation:** `RSAKeyGenerator` in nimbus-jose-jwt is reached through spring-security-oauth2-jose. It constructs at lines 58 and 72, calls `KeyPairGenerator.getInstance("RSA")` at lines 89, 91 and 93, and generates the key pair at line 105.
- **RSA key parsing:** `RsaKeyConverters` in spring-security-core builds an RSA private key from PKCS#8 at line 105.

**Unreachable** (the scanner found no call path from the entry point), all in Bouncy Castle:
- **RSA:** I listed the RSA key-pair generators (`RSAKeyPairGenerator`, the JCA `KeyPairGeneratorSpi`), PKCS#1 encoding, `PSSSigner` and `JcaContentSignerBuilder`.
- **DSA:** `DSAKeyPairGenerator` and `DSASigner`.
- **ECDSA and ECDH:** `BcITSContentVerifierProvider`, the EC `KeyAgreementSpi` and `IESCipher`.
- **Ed25519 and X25519:** the Ed25519 key-pair generator and `SignatureSpi`, and the X25519 key-pair generator and `KeyAgreementSpi`.
- **MD5:** `DigestFactory`, `MD5.java` and `BrokenPBE`.
- **SHA-1:** `DigestFactory`, `SHA1.java` and `PEMUtilities`.

**Left out:**
- About 1,766 findings have unknown reachability. This includes the MD5 uses in Guava, commons-io, Netty, angus-mail, PostgreSQL and Spring Security, and the Ed25519 uses in nimbus-jose-jwt and r2dbc-mariadb. I made no claim on any of them.
- I did not claim `HmacSHA1` in two-factor-auth (`TimeBasedOneTimePasswordUtil.java`, line 559), which is reachable. It is a MAC, not a bare SHA-1 hash.

```json
{"claims": [
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[58,58],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[72,72],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[89,89],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[91,91],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[93,93],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[105,105],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-core@7.2.0","file":"org/springframework/security/converter/RsaKeyConverters.java","lines":[105,105],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/generators/RSAKeyPairGenerator.java","lines":[36,36],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/KeyPairGeneratorSpi.java","lines":[98,98],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/encodings/PKCS1Encoding.java","lines":[65,65],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/encodings/OAEPEncoding.java","lines":[43,43],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/PSSSigner.java","lines":[118,118],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/RSADigestSigner.java","lines":[32,32],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/X931Signer.java","lines":[60,60],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[259,259],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java","lines":[76,76],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/operator/bc/BcRSAAsymmetricKeyUnwrapper.java","lines":[39,39],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/generators/DSAKeyPairGenerator.java","lines":[41,41],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/DSASigner.java","lines":[41,41],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/its/bc/BcITSContentVerifierProvider.java","lines":[128,128],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/KeyPairGeneratorSpi.java","lines":[43,43],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/IESCipher.java","lines":[512,512],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/KeyAgreementSpi.java","lines":[323,323],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/CompositeMLKEMEngine.java","lines":[519,519],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/generators/Ed25519KeyPairGenerator.java","lines":[26,26],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/edec/SignatureSpi.java","lines":[138,138],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/generators/X25519KeyPairGenerator.java","lines":[26,26],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/edec/KeyAgreementSpi.java","lines":[184,184],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/pqc/crypto/xwing/XWingKEMGenerator.java","lines":[77,77],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/util/DigestFactory.java","lines":[127,127],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/GMCipherSpi.java","lines":[364,364],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/digest/MD5.java","lines":[46,46],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jce/provider/BrokenPBE.java","lines":[295,295],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jce/provider/BrokenPBE.java","lines":[313,313],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jce/provider/BrokenPBE.java","lines":[330,330],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/util/DigestFactory.java","lines":[132,132],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/digest/SHA1.java","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/keystore/bc/BcKeyStoreSpi.java","lines":[924,924],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jce/provider/BrokenPBE.java","lines":[298,298],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/openssl/jcajce/PEMUtilities.java","lines":[95,95],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/cert/jcajce/JcaX509ExtensionUtils.java","lines":[55,55],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```