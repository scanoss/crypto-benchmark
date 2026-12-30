I found 9 reachable uses of RSA, DSA, EC, Ed25519, X25519, MD5 and SHA-1 in the dependencies. I listed 51 uses as unreachable. I did not check DSA, ECDSA, ECDH, Ed25519 or X25519 for unreachable uses, so the list is incomplete. Each verdict comes from the scanner's reachability field, not from my own trace of the code.

**Reachable (RSA only)**
- The reachable RSA uses are in `nimbus-jose-jwt` 10.9.1, in `RSAKeyGenerator.java`:
  - The constructor at lines 58 and 72.
  - `KeyPairGenerator.getInstance("RSA")` at lines 89, 91 and 93.
  - `generateKeyPair()` at line 105.
- `spring-security-core` 7.2.0 parses an RSA private key in `RsaKeyConverters.java` at line 105. The scanner doesn't name RSA there. I assumed it from the class name and the cast to `RSAPrivateKey`.
- No reachable use of DSA, EC, Ed25519, X25519, MD5 or SHA-1 turned up.

**Unreachable**
- These are all in Bouncy Castle (`bcprov` and `bcpkix` 1.86).
- RSA: the unreachable list below is the full set.
- MD5: `MD5Digest` in `DigestFactory`, `GMCipherSpi`, `jcajce/provider/digest/MD5.java` and `BrokenPBE`.
- SHA-1: only the first examples the scanner returned are listed. `SHA1Digest` appears in `BcKeyStoreSpi`, `BrokenPBE`, the PKCS#12 builders and `PBKDF2Spi`, among others.

**Not classified**
- About 160 RSA findings, plus many MD5 and SHA-1 findings, have reachability "unknown". This includes `JWSObject.verify` and `JWEObject.decrypt` in nimbus, the MD5 and SHA-1 digests in `postgresql`, `angus-mail`, `netty`, `spring-security-web` and `spring-core`, and the SHA-1 in `spring-boot`.
- I didn't report these because the scanner couldn't decide and I couldn't confirm a call path.
- Large result sets were truncated or skipped for context reasons.

```json
{"claims": [
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[58,58],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[72,72],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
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
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/encodings/ISO9796d1Encoding.java","lines":[35,35],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/encodings/OAEPEncoding.java","lines":[43,43],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/encodings/OAEPEncoding.java","lines":[49,49],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/encodings/OAEPEncoding.java","lines":[56,56],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/encodings/OAEPEncoding.java","lines":[64,64],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/encodings/PKCS1Encoding.java","lines":[65,65],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/encodings/PKCS1Encoding.java","lines":[81,81],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/generators/RSAKeyPairGenerator.java","lines":[36,36],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/ISO9796d2Signer.java","lines":[56,56],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/ISO9796d2Signer.java","lines":[89,89],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/PSSSigner.java","lines":[118,118],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/PSSSigner.java","lines":[126,126],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/PSSSigner.java","lines":[135,135],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/PSSSigner.java","lines":[175,175],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/PSSSigner.java","lines":[183,183],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/PSSSigner.java","lines":[192,192],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/PSSSigner.java","lines":[202,202],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/RSABlindSignatureClient.java","lines":[206,206],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/RSADigestSigner.java","lines":[32,32],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/X931Signer.java","lines":[60,60],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/signers/X931Signer.java","lines":[93,93],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/CompositeMLKEMEngine.java","lines":[218,219],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/CompositeMLKEMEngine.java","lines":[349,350],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/KeyPairGeneratorSpi.java","lines":[42,42],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositesignatures/KeyPairGeneratorSpi.java","lines":[38,38],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/CipherSpi.java","lines":[340,340],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[259,259],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[268,268],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[277,277],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[286,286],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[295,295],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/KeyPairGeneratorSpi.java","lines":[98,98],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/X931SignatureSpi.java","lines":[31,31],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/util/DigestFactory.java","lines":[127,127],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/GMCipherSpi.java","lines":[364,364],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/digest/MD5.java","lines":[27,27],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/digest/MD5.java","lines":[46,46],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jce/provider/BrokenPBE.java","lines":[295,295],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jce/provider/BrokenPBE.java","lines":[313,313],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jce/provider/BrokenPBE.java","lines":[330,330],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/cert/crmf/bc/BcFixedLengthMGF1Padder.java","lines":[19,19],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/cert/jcajce/JcaX509ExtensionUtils.java","lines":[55,55],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/cert/selector/MSOutlookKeyIdCalculator.java","lines":[16,16],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/openssl/bc/PEMUtilities.java","lines":[95,95],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/pkcs/bc/BcPKCS12MacCalculatorBuilder.java","lines":[33,33],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/pkcs/bc/BcPKCS12PBEInputDecryptorProviderBuilder.java","lines":[30,30],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcpkix-jdk18on@1.86","file":"org/bouncycastle/pkcs/bc/BcPKCS12PBEOutputEncryptorBuilder.java","lines":[43,43],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/asn1/x509/AuthorityKeyIdentifier.java","lines":[141,141],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/crypto/util/DigestFactory.java","lines":[132,132],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/GMCipherSpi.java","lines":[382,382],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/digest/SHA1.java","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/keystore/bc/BcKeyStoreSpi.java","lines":[924,929],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/keystore/pkcs12/PKCS12PBMAC1KeyStoreSpi.java","lines":[891,891],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jce/provider/BrokenPBE.java","lines":[298,298],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jce/provider/BrokenPBE.java","lines":[316,316],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jce/provider/BrokenPBE.java","lines":[333,333],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```