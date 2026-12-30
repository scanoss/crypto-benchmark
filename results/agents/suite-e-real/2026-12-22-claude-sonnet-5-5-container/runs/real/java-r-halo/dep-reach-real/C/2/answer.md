Seven uses in the dependencies are reachable from `run.halo.app.Application`, and all seven are RSA. The inventory also marks many other uses unreachable, mostly in Bouncy Castle. The list below isn't exhaustive. I haven't confirmed any of these paths myself. The verdicts are the scanner's reachability labels, which I took as given.

**Reachable (RSA only)**
- Nimbus `jwk/gen/RSAKeyGenerator.java` is reached through `RSAKey.Builder.keyIDFromThumbprint`.
  - The constructors are at lines 58 and 72.
  - `KeyPairGenerator.getInstance("RSA")` is at lines 89, 91 and 93.
  - `generateKeyPair()` is at line 105.
- `spring-security-core`'s `RsaKeyConverters.java` line 105 calls `KeyFactory.generatePrivate` to parse an RSA PKCS#8 private key.

**Unreachable**
- **RSA:** this covers the Bouncy Castle PKCS#1 v1.5, OAEP, PSS, X9.31 and ISO9796 engines and signers, the `rsa` JCA provider SPI classes, and the composite-KEM RSA OAEP ciphers.
- **ECDSA, ECDH and ECGOST:** the BC `ec` provider's `SignatureSpi`, `KeyAgreementSpi` and `IESCipher`, and `BcITSContentVerifierProvider`.
- **X25519 and Ed25519:** the BC edec provider, `DHKEM`, and the XWing KEM and key-pair generators.
- **SHA-1 and MD5:** BC `SHA1Digest` and `MD5Digest` uses in the key store, PBE and `DigestFactory` classes.

**Not covered**
- **"Unknown" findings:** the inventory labels another group of findings "unknown" rather than reachable or unreachable. I did not claim any of them. They include Ed25519 in Nimbus and the MariaDB driver, MD5 in Guava, Postgres, Spring Security and Angus Mail, and several SHA-1 and DSA findings. The scanner could not settle them and I did not verify them.
- **Skipped findings:** the first two groups below. Given the number of findings, I skipped them to keep the list short.
  - Repeated BC findings on the same line, such as the per-hash RSA-PSS and ECDSA variants.
  - Class-constructor findings with no source call, which the scanner records by API name only.
  - The `HmacSHA1` use in `two-factor-auth` at `TimeBasedOneTimePasswordUtil` line 559. It is reachable, but it is an HMAC rather than a plain SHA-1 hash, so I left it out.

```json
{"claims": [
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[58,58],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[72,72],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[89,89],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[91,91],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[93,93],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[105,105],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-core@7.2.0","file":"org/springframework/security/converter/RsaKeyConverters.java","lines":[105,105],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/RSABlindSignatureClient.java","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/RSADigestSigner.java","lines":[32,32],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/CompositeMLKEMEngine.java","lines":[218,219],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/CompositeMLKEMEngine.java","lines":[349,350],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/KeyPairGeneratorSpi.java","lines":[42,42],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/CipherSpi.java","lines":[340,340],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/KeyPairGeneratorSpi.java","lines":[98,98],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/X931SignatureSpi.java","lines":[31,31],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[259,259],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[376,376],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/operator/bc/BcRSAAsymmetricKeyUnwrapper.java","lines":[39,39],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/its/bc/BcITSContentVerifierProvider.java","lines":[128,128],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/CompositeMLKEMEngine.java","lines":[249,250],"algorithm":"ECDH","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/CompositeMLKEMEngine.java","lines":[519,519],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/CompositeMLKEMEngine.java","lines":[528,529],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/IESCipher.java","lines":[512,512],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/KeyAgreementSpi.java","lines":[323,323],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/SignatureSpi.java","lines":[69,69],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/SignatureSpi.java","lines":[114,114],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/SignatureSpi.java","lines":[132,132],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/SignatureSpi.java","lines":[150,150],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/SignatureSpi.java","lines":[332,332],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ecgost/SignatureSpi.java","lines":[44,44],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/BIP340Signer.java","lines":[62,62],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/hpke/DHKEM.java","lines":[111,111],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/edec/KeyAgreementSpi.java","lines":[184,184],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/edec/SignatureSpi.java","lines":[138,138],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/pqc/crypto/xwing/XWingKEMGenerator.java","lines":[77,77],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/pqc/crypto/xwing/XWingKeyPairGenerator.java","lines":[65,65],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/util/DigestFactory.java","lines":[127,127],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/digest/MD5.java","lines":[46,46],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jce/provider/BrokenPBE.java","lines":[295,295],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/util/DigestFactory.java","lines":[132,132],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/digest/SHA1.java","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/keystore/bc/BcKeyStoreSpi.java","lines":[924,924],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jce/provider/BrokenPBE.java","lines":[298,298],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/asn1/x509/AuthorityKeyIdentifier.java","lines":[141,141],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/cert/jcajce/JcaX509ExtensionUtils.java","lines":[55,55],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/openssl/bc/PEMUtilities.java","lines":[95,95],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```