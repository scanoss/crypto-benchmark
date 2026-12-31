Only one use in the dependencies is reachable from `com.netflix.conductor.Conductor.main`: the MD5 digest in PDFBox. The inventory scanner reported it reachable, and I checked the source. `SecurityHandler.java:262` calls `MessageDigests.getMD5()`, which is the `MessageDigest.getInstance("MD5")` at `MessageDigests.java:39`.

- **Reachable:** that one PDFBox MD5 call.
- **Unreachable:** the uses listed below. They are the MD5, SHA-1, RSA, ECDSA and Ed25519 uses the scanner marked unreachable, except the Spring Security RSA ones (item 3), which I list as ranges but did not inspect. Of the Bouncy Castle uses, I list only the Ed25519 and MD5 ones.
- **Unknown:** I left out 633 findings the scanner could not resolve. They include Guava, MySQL, Tomcat, Kafka and parts of Bouncy Castle. Several of these are MD5 or SHA-1 uses, and the RSA and ECDSA ones in MySQL and Kafka are among them.

Notes on what the list omits or approximates:

1. **`DigestUtils.java:170` (commons-codec):** The scanner marks this line reachable for MD5, SHA-1, SHA-256 and SHA3-224. Its call chain only goes through `sha256Hex`, so the algorithm that line actually runs is SHA-256. I did not claim MD5 or SHA-1 for it.
2. **Bouncy Castle:** I did not list the other Bouncy Castle uses (X25519, RSA, DSA and ECDSA), and the Ed25519 and MD5 ones are only a partial subset.
3. **Spring Security RSA ranges:** `RsaRawEncryptor.java` and `RsaSecretEncryptor.java` hold dozens of per-line RSA findings. I collapsed them into line ranges that cover each class's cipher and key-handling calls.
4. **DSA:** I did not check whether any DSA use outside Bouncy Castle exists.

```json
{"claims": [
{"component":"pkg:maven/org.apache.pdfbox/pdfbox@3.0.5","file":"org/apache/pdfbox/pdmodel/encryption/MessageDigests.java","lines":[39,39],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:maven/com.google.http-client/google-http-client@1.44.1","file":"com/google/api/client/util/SecurityUtils.java","lines":[124,124],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/com.google.http-client/google-http-client@1.44.1","file":"com/google/api/client/util/SecurityUtils.java","lines":[129,129],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/com.google.http-client/google-http-client@1.44.1","file":"com/google/api/client/util/SecurityUtils.java","lines":[134,134],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/com.google.auth/google-auth-library-oauth2-http@1.23.0","file":"com/google/auth/oauth2/ServiceAccountCredentials.java","lines":[720,720],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/com.google.auth/google-auth-library-oauth2-http@1.23.0","file":"com/google/auth/oauth2/ServiceAccountJwtAccessCredentials.java","lines":[410,410],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaRawEncryptor.java","lines":[51,79],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaRawEncryptor.java","lines":[94,113],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaSecretEncryptor.java","lines":[61,134],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaSecretEncryptor.java","lines":[151,170],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[156,156],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/io.nats/jnats@2.27.0","file":"io/nats/client/NKey.java","lines":[646,646],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/io.nats/jnats@2.27.0","file":"io/nats/client/NKey.java","lines":[673,673],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/net.i2p.crypto/eddsa@0.3.0","file":"net/i2p/crypto/eddsa/EdDSAEngine.java","lines":[94,94],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/net.i2p.crypto/eddsa@0.3.0","file":"net/i2p/crypto/eddsa/EdDSAEngine.java","lines":[102,102],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/net.i2p.crypto/eddsa@0.3.0","file":"net/i2p/crypto/eddsa/KeyPairGenerator.java","lines":[77,77],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/signers/Ed25519Signer.java","lines":[23,23],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/generators/Ed25519KeyPairGenerator.java","lines":[26,26],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/generators/X25519KeyPairGenerator.java","lines":[26,26],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/signers/RSADigestSigner.java","lines":[68,68],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/DigestUtils.java","lines":[503,503],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/DigestUtils.java","lines":[619,619],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/Md5Crypt.java","lines":[299,299],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.httpcomponents/httpclient@4.5.13","file":"org/apache/http/impl/auth/NTLMEngineImpl.java","lines":[1848,1848],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.httpcomponents.client5/httpclient5@5.6.4","file":"org/apache/hc/client5/http/impl/auth/NTLMEngineImpl.java","lines":[1828,1828],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.postgresql/postgresql@42.7.13","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.logging.log4j/log4j-core@2.25.5","file":"org/apache/logging/log4j/core/util/NameUtil.java","lines":[59,59],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/io.netty/netty-codec-http@4.2.17.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/software.amazon.awssdk/sdk-core@2.31.68","file":"software/amazon/awssdk/core/checksums/Sha1Checksum.java","lines":[63,63],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```