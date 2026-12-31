Most of the findings that the scanner marks reachable or unreachable are unreachable. They are almost all in Bouncy Castle (bcprov and bcpkix). The reachable ones in these classes are RSA in Nimbus JOSE and spring-security-core.

**Scope limits**
- This list is incomplete. The inventory gives about 1,770 findings no verdict ("unknown"), including most Nimbus ECDSA, ECDH, Ed25519 and RSA calls, the MD5 and SHA-1 calls in Guava, Postgres, Angus Mail and Spring, and the MariaDB Ed25519 calls. The question allows only "reachable" or "unreachable", so I left those out.
- I did not read the source or trace call paths myself. The verdicts come from the scanner's reachability field.
- Some multi-line Bouncy Castle ECDSA and SHA-1 sites, such as `ec/SignatureSpi.java` and `BcKeyStoreSpi`, are summarized below rather than claimed line by line.
- I left out HMAC-SHA1 in `two-factor-auth` (`TimeBasedOneTimePasswordUtil.java:559`, reachable). It is an HMAC use, so I did not count it as SHA-1 hashing. It is reachable if you want to treat it as SHA-1.

**Reachable**
- RSA key generation in nimbus-jose-jwt `RSAKeyGenerator.java`, lines 89, 91, 93 and 105. The scanner traces it from `RSAKey.Builder.keyIDFromThumbprint`.
- RSA private-key parsing in spring-security-core `RsaKeyConverters.java:105` (`KeyFactory.generatePrivate`).

**Unreachable**
- **RSA (Bouncy Castle):**
  - PKCS#1 v1.5 and OAEP encodings.
  - PSS signer.
  - X9.31 signer.
  - ISO9796-2 signer.
  - `RSADigestSigner` and the JCA `DigestSignatureSpi`.
  - `RSAKeyPairGenerator`.
  - The composite-signature and composite-KEM key-pair generators and `CompositeMLKEMEngine` OAEP.
  - `JcaContentSignerBuilder`.
- **DSA:** `DSASigner`, `DSAKeyPairGenerator` and `JcaContentSignerBuilder`.
- **ECDSA:** the JCA `ec/SignatureSpi` variants (lines 69–404), `JcaContentSignerBuilder`, `BcITSContentVerifierProvider:128`, and the JCA helper classes' `ECDSA-SHA256` entries.
- **ECDH and X25519:**
  - EC key-pair generators.
  - `ec/KeyAgreementSpi`.
  - `edec/KeyAgreementSpi`.
  - HPKE `DHKEM`.
  - X-Wing.
  - `CompositeMLKEMEngine:519`.
- **Ed25519:** the Bouncy Castle keygen and signer classes.
- **MD5:** `DigestFactory:127`, `jcajce/provider/digest/MD5`, `GMCipherSpi:364`, `BrokenPBE`, and the PBKDF1-MD5 generator.
- **SHA-1:** `DigestFactory:132`, `jcajce/provider/digest/SHA1`, `BcKeyStoreSpi`, `BrokenPBE`, the PKCS#12 builders, the PBKDF1 and PBKDF2 generators, the KDF1 and KDF2 generators, `JcaX509ExtensionUtils:55`, `AuthorityKeyIdentifier:141`, and the SHA-1 PSS variants.

```json
{"claims": [
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[89,89],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[91,91],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[93,93],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[105,105],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-core@7.2.0","file":"org/springframework/security/converter/RsaKeyConverters.java","lines":[105,105],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/operator/bc/BcRSAAsymmetricKeyUnwrapper.java","lines":[39,39],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java","lines":[76,76],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java","lines":[114,114],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java","lines":[130,130],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java","lines":[136,136],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java","lines":[141,141],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java","lines":[76,76],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java","lines":[114,114],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java","lines":[130,130],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java","lines":[136,136],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java","lines":[141,141],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java","lines":[76,76],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java","lines":[114,114],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java","lines":[130,130],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java","lines":[136,136],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/operator/jcajce/JcaContentSignerBuilder.java","lines":[141,141],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/its/bc/BcITSContentVerifierProvider.java","lines":[128,128],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/encodings/OAEPEncoding.java","lines":[43,43],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/encodings/PKCS1Encoding.java","lines":[65,65],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/encodings/PKCS1Encoding.java","lines":[81,81],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/generators/RSAKeyPairGenerator.java","lines":[36,36],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/PSSSigner.java","lines":[118,118],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/PSSSigner.java","lines":[126,126],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/PSSSigner.java","lines":[135,135],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/PSSSigner.java","lines":[175,175],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/PSSSigner.java","lines":[183,183],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/PSSSigner.java","lines":[192,192],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/PSSSigner.java","lines":[202,202],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/RSADigestSigner.java","lines":[32,32],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/X931Signer.java","lines":[60,60],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/X931Signer.java","lines":[93,93],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/ISO9796d2Signer.java","lines":[56,56],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/ISO9796d2Signer.java","lines":[89,89],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/RSABlindSignatureClient.java","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/CompositeMLKEMEngine.java","lines":[218,219],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/CompositeMLKEMEngine.java","lines":[349,350],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/KeyPairGeneratorSpi.java","lines":[42,42],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositesignatures/KeyPairGeneratorSpi.java","lines":[38,38],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/CipherSpi.java","lines":[340,340],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/KeyPairGeneratorSpi.java","lines":[98,98],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/X931SignatureSpi.java","lines":[31,31],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[259,259],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/util/DefaultJcaJceHelper.java","lines":[40,40],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/generators/DSAKeyPairGenerator.java","lines":[41,41],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/DSASigner.java","lines":[41,41],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/SignatureSpi.java","lines":[69,69],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/SignatureSpi.java","lines":[105,105],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/SignatureSpi.java","lines":[222,222],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/SignatureSpi.java","lines":[314,314],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/util/DefaultJcaJceHelper.java","lines":[107,107],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/hpke/DHKEM.java","lines":[79,79],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/hpke/DHKEM.java","lines":[111,111],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/CompositeMLKEMEngine.java","lines":[519,519],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/CompositeMLKEMEngine.java","lines":[519,519],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/CompositeMLKEMEngine.java","lines":[528,529],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/IESCipher.java","lines":[438,438],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/IESCipher.java","lines":[512,512],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/IESCipher.java","lines":[555,555],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/IESKEMCipher.java","lines":[327,327],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/KeyAgreementSpi.java","lines":[323,323],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/KeyAgreementSpi.java","lines":[602,602],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/KeyPairGeneratorSpi.java","lines":[43,43],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/GMKeyPairGeneratorSpi.java","lines":[43,43],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/edec/KeyAgreementSpi.java","lines":[173,173],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/edec/KeyAgreementSpi.java","lines":[184,184],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/generators/X25519KeyPairGenerator.java","lines":[26,26],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/pqc/crypto/xwing/XWingKEMGenerator.java","lines":[59,59],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/pqc/crypto/xwing/XWingKEMGenerator.java","lines":[77,77],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/pqc/crypto/xwing/XWingKeyPairGenerator.java","lines":[65,65],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/generators/Ed25519KeyPairGenerator.java","lines":[26,26],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/Ed25519phSigner.java","lines":[22,22],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/edec/SignatureSpi.java","lines":[131,131],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/edec/SignatureSpi.java","lines":[138,138],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/util/DigestFactory.java","lines":[127,127],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/generators/PKCS5S1ParametersGenerator.java","lines":[28,28],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/GMCipherSpi.java","lines":[364,364],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/digest/MD5.java","lines":[46,46],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jce/provider/BrokenPBE.java","lines":[295,295],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jce/provider/BrokenPBE.java","lines":[313,313],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jce/provider/BrokenPBE.java","lines":[330,330],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/util/DigestFactory.java","lines":[132,132],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/digest/SHA1.java","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/GMCipherSpi.java","lines":[382,382],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/keystore/bc/BcKeyStoreSpi.java","lines":[929,929],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/keystore/bc/BcKeyStoreSpi.java","lines":[993,993],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/keystore/bc/BcKeyStoreSpi.java","lines":[1095,1095],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/keystore/bc/BcKeyStoreSpi.java","lines":[1134,1134],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jce/provider/BrokenPBE.java","lines":[316,316],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jce/provider/BrokenPBE.java","lines":[333,333],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/generators/KDF1BytesGenerator.java","lines":[18,18],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/generators/KDF2BytesGenerator.java","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/generators/PKCS5S2ParametersGenerator.java","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/asn1/x509/AuthorityKeyIdentifier.java","lines":[141,141],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/cert/jcajce/JcaX509ExtensionUtils.java","lines":[55,55],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/cert/selector/MSOutlookKeyIdCalculator.java","lines":[16,16],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/cert/crmf/bc/BcFixedLengthMGF1Padder.java","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/pkcs/bc/BcPKCS12MacCalculatorBuilder.java","lines":[33,33],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/pkcs/bc/BcPKCS12PBEInputDecryptorProviderBuilder.java","lines":[30,30],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/pkcs/bc/BcPKCS12PBEOutputEncryptorBuilder.java","lines":[43,43],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```