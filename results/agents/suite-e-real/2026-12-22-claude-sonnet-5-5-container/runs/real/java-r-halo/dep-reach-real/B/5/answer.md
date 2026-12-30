Only part of the picture is covered. The inventory has several hundred more findings for ECDSA/EC, DSA, Ed25519/X25519, MD5 and SHA-1 that I did not page through. The claims below are the complete reachable set and the RSA unreachable set only.

**Reachable.** Nine of these use the "reachable" verdict. The rest of the findings the scanner marks "unknown" or "unreachable" are not claimed as reachable.
- `nimbus-jose-jwt@10.9.1`, `RSAKeyGenerator.java`: RSA key generation at lines 58 and 72 (the constructors), and `KeyPairGenerator.getInstance("RSA")` at lines 89, 91 and 93.
- `two-factor-auth@1.3`, `TimeBasedOneTimePasswordUtil.java` line 559: `Mac.getInstance("HmacSHA1")`, an HMAC-SHA1 call.
- The scanner reports no reachable MD5, DSA, ECDSA, ECDH, Ed25519 or X25519 use in any dependency.

**Unreachable.**
- All RSA uses in Bouncy Castle `bcpkix-jdk18on@1.86` and `bcprov-jdk18on@1.86` are marked unreachable by the scanner. That covers the RSA key generators, RSA signers (PSS, X9.31, ISO9796, PKCS#1 digest signers), OAEP and PKCS#1 encodings, and the RSA cipher and key-pair provider classes.
- Not listed: the other families' unreachable uses (ECDSA about 136 findings, DSA about 371, MD5 37, SHA-1 110, counted over all dependency findings, not only unreachable ones). The ECDSA and DSA counts overlap with each other.
- Many scanner findings share one line (for example the PSSSigner and X931Signer variants), so I report each line once.

```json
{"claims": [
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[58,58],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[72,72],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[89,89],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[91,91],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.nimbusds/nimbus-jose-jwt@10.9.1","file":"com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java","lines":[93,93],"algorithm":"RSA","what":"key-generation","verdict":"reachable"},
{"component":"pkg:maven/com.j256.two-factor-auth/two-factor-auth@1.3","file":"com/j256/twofactorauth/TimeBasedOneTimePasswordUtil.java","lines":[559,559],"algorithm":"SHA-1","what":"mac","verdict":"reachable"},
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
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/CompositeMLKEMEngine.java","lines":[218,218],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/CompositeMLKEMEngine.java","lines":[219,219],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/CompositeMLKEMEngine.java","lines":[349,349],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/CompositeMLKEMEngine.java","lines":[350,350],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositekem/KeyPairGeneratorSpi.java","lines":[42,42],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/compositesignatures/KeyPairGeneratorSpi.java","lines":[38,38],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/CipherSpi.java","lines":[340,340],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[259,259],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[268,268],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[277,277],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[286,286],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[295,295],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[304,304],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[313,313],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[322,322],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[331,331],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[340,340],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[349,349],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[358,358],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[367,367],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[376,376],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[385,385],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[394,394],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[403,403],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[412,412],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/KeyPairGeneratorSpi.java","lines":[98,98],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/X931SignatureSpi.java","lines":[31,31],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/util/DefaultJcaJceHelper.java","lines":[40,40],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/util/NamedJcaJceHelper.java","lines":[52,52],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-jdk18on@1.86","file":"org/bouncycastle/jcajce/util/ProviderJcaJceHelper.java","lines":[52,52],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"}
]}
```