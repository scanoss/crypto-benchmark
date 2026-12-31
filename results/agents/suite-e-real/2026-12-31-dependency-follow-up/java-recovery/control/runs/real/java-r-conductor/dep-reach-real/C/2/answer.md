Only one use in the target algorithm set is reachable from `com.netflix.conductor.Conductor.main`. It is the MD5 digest in pdfbox. All the others in the inventory are unreachable or undetermined. This comes from the scanner's inventory, and I did not open the dependency source to check the call paths myself.

**Reachable (1)**
- `pdfbox@3.0.5`, `MessageDigests.java:39`, MD5. The call chain runs `PDDocument.save` → `COSWriter` → … → `SecurityHandler.calcFinalKey`.

**Excluded**
- `commons-codec` `DigestUtils.java:170` is tagged reachable and labelled MD5 and SHA-1. The chain only goes through `sha256Hex` → `getDigest`, so the real algorithm is SHA-256. I left it out.
- The scanner could not decide reachability for 79 other RSA, EC, MD5 and SHA-1 findings, so they carry no verdict and I did not claim them. They include these:
  - Guava, Tomcat, Redisson, Spring Boot and MySQL SHA-1/HMAC-SHA1 calls.
  - The MySQL RSA-OAEP and RSA-SHA256 calls.
  - The Kafka RSA and ECDSA signature calls.
  - pdfbox SHA-1 at line 55.
  - The BouncyCastle ECDH and X25519 agreements.
- The unreachable list below is one claim per call site, taken from the scanner's per-algorithm findings. Several findings on one line are merged into one claim.
- In the repetitive BouncyCastle `PSSSigner`, `DigestSignatureSpi` and `ec/SignatureSpi` files, and in the spring-security-crypto RSA encryptor files, I kept only a representative subset of lines.
- The DSA search returned 243 findings. I read the first 200 and then the remaining 43, so I saw all of them.

**Unreachable**
- BouncyCastle `bcprov-lts8on@2.73.13`: RSA (PSS, PKCS1, OAEP, X9.31, ISO9796), DSA, ECDSA, SM2, ECGOST, ECDH-cofactor, Ed25519, Ed25519ph, X25519 and SHA-1 (digest, HMAC, KDF, MGF1, keystore).
- spring-security-crypto: RSA encryptors and the MD5 and SHA-1 password encoders.
- commons-codec: MD5, SHA-1, HMAC-MD5 and HMAC-SHA1 utilities.
- i2p `eddsa`, `jnats` `NKey`, google-http-client and google-auth-library signatures.
- MD5 and SHA-1 digests in Cassandra, log4j, Netty, httpclient and httpclient5, Postgres, SQLite, AWS SDK, Jedis, OpenSearch and Elasticsearch, and Nashorn.

```json
{"claims": [
{"component":"pkg:maven/org.apache.pdfbox/pdfbox@3.0.5","file":"org/apache/pdfbox/pdmodel/encryption/MessageDigests.java","lines":[39,39],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:maven/com.azure/azure-storage-common@12.24.1","file":"com/azure/storage/common/implementation/UploadUtils.java","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/com.datastax.cassandra/cassandra-driver-core@3.10.2","file":"com/datastax/driver/core/PagingState.java","lines":[88,88],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/com.datastax.cassandra/cassandra-driver-core@3.10.2","file":"com/datastax/driver/core/Token.java","lines":[566,566],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/com.datastax.cassandra/cassandra-driver-core@3.10.2","file":"com/datastax/driver/core/utils/UUIDs.java","lines":[124,124],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/com.google.cloud/google-cloud-core@2.36.1","file":"com/google/cloud/testing/BaseEmulatorHelper.java","lines":[459,459],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/DigestUtils.java","lines":[503,503],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/DigestUtils.java","lines":[517,517],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/DigestUtils.java","lines":[528,528],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/DigestUtils.java","lines":[619,619],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/DigestUtils.java","lines":[633,633],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/DigestUtils.java","lines":[645,645],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/HmacUtils.java","lines":[262,262],"algorithm":"HMAC-MD5","what":"mac","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/HmacUtils.java","lines":[284,284],"algorithm":"HMAC-MD5","what":"mac","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/HmacUtils.java","lines":[301,301],"algorithm":"HMAC-MD5","what":"mac","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/HmacUtils.java","lines":[318,318],"algorithm":"HMAC-MD5","what":"mac","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/HmacUtils.java","lines":[340,340],"algorithm":"HMAC-MD5","what":"mac","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/HmacUtils.java","lines":[357,357],"algorithm":"HMAC-MD5","what":"mac","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/HmacUtils.java","lines":[376,376],"algorithm":"HMAC-SHA1","what":"mac","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/HmacUtils.java","lines":[398,398],"algorithm":"HMAC-SHA1","what":"mac","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/HmacUtils.java","lines":[415,415],"algorithm":"HMAC-SHA1","what":"mac","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/HmacUtils.java","lines":[432,432],"algorithm":"HMAC-SHA1","what":"mac","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/HmacUtils.java","lines":[454,454],"algorithm":"HMAC-SHA1","what":"mac","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/HmacUtils.java","lines":[471,471],"algorithm":"HMAC-SHA1","what":"mac","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/Md5Crypt.java","lines":[299,299],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/Md5Crypt.java","lines":[319,319],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/commons-codec/commons-codec@1.15","file":"org/apache/commons/codec/digest/Md5Crypt.java","lines":[360,360],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/io.netty/netty-codec-http@4.2.17.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[37,37],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/io.netty/netty-codec-http@4.2.17.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.httpcomponents.client5/httpclient5@5.6.4","file":"org/apache/hc/client5/http/impl/auth/NTLMEngineImpl.java","lines":[1828,1828],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.httpcomponents/httpclient@4.5.13","file":"org/apache/http/impl/auth/NTLMEngineImpl.java","lines":[1848,1848],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.logging.log4j/log4j-core@2.25.5","file":"org/apache/logging/log4j/core/util/NameUtil.java","lines":[59,59],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.25","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[591,591],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.elasticsearch/elasticsearch@7.17.29","file":"org/elasticsearch/common/hash/MessageDigests.java","lines":[33,33],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.opensearch/opensearch@2.19.8","file":"org/opensearch/common/hash/MessageDigests.java","lines":[51,51],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.postgresql/postgresql@42.7.13","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.postgresql/postgresql@42.7.13","file":"org/postgresql/util/PasswordUtil.java","lines":[121,121],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.xerial/sqlite-jdbc@3.49.0.0","file":"org/sqlite/SQLiteJDBCLoader.java","lines":[137,137],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/redis.clients/jedis@7.4.1","file":"redis/clients/jedis/util/Hashing.java","lines":[24,24],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/software.amazon.awssdk/sdk-core@2.31.68","file":"software/amazon/awssdk/core/checksums/Md5Checksum.java","lines":[63,63],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/software.amazon.awssdk/sdk-core@2.31.68","file":"software/amazon/awssdk/core/checksums/Sha1Checksum.java","lines":[63,63],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/software.amazon.awssdk/sqs@2.31.68","file":"software/amazon/awssdk/services/sqs/internal/MessageMD5ChecksumInterceptor.java","lines":[243,243],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/software.amazon.awssdk/utils@2.31.68","file":"software/amazon/awssdk/utils/Md5Utils.java","lines":[47,47],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/software.amazon.awssdk/utils@2.31.68","file":"software/amazon/awssdk/utils/Md5Utils.java","lines":[80,80],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.openjdk.nashorn/nashorn-core@15.4","file":"org/openjdk/nashorn/internal/codegen/OptimisticTypesPersistence.java","lines":[384,384],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.openjdk.nashorn/nashorn-core@15.4","file":"org/openjdk/nashorn/internal/codegen/OptimisticTypesPersistence.java","lines":[575,575],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/com.google.http-client/google-http-client@1.44.1","file":"com/google/api/client/util/SecurityUtils.java","lines":[124,124],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/com.google.http-client/google-http-client@1.44.1","file":"com/google/api/client/util/SecurityUtils.java","lines":[129,129],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/com.google.http-client/google-http-client@1.44.1","file":"com/google/api/client/util/SecurityUtils.java","lines":[134,134],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/com.google.auth/google-auth-library-oauth2-http@1.23.0","file":"com/google/auth/oauth2/ServiceAccountCredentials.java","lines":[720,720],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/com.google.auth/google-auth-library-oauth2-http@1.23.0","file":"com/google/auth/oauth2/ServiceAccountJwtAccessCredentials.java","lines":[410,410],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/io.nats/jnats@2.27.0","file":"io/nats/client/NKey.java","lines":[646,646],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/io.nats/jnats@2.27.0","file":"io/nats/client/NKey.java","lines":[673,673],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/net.i2p.crypto/eddsa@0.3.0","file":"net/i2p/crypto/eddsa/EdDSAEngine.java","lines":[94,94],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/net.i2p.crypto/eddsa@0.3.0","file":"net/i2p/crypto/eddsa/EdDSAEngine.java","lines":[102,102],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/net.i2p.crypto/eddsa@0.3.0","file":"net/i2p/crypto/eddsa/KeyPairGenerator.java","lines":[77,77],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/factory/PasswordEncoderFactories.java","lines":[78,78],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/factory/PasswordEncoderFactories.java","lines":[84,84],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/password/Digester.java","lines":[66,66],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/password/LdapShaPasswordEncoder.java","lines":[113,113],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/password/MessageDigestPasswordEncoder.java","lines":[103,103],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[156,156],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaRawEncryptor.java","lines":[51,51],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaRawEncryptor.java","lines":[94,94],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaSecretEncryptor.java","lines":[61,61],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaSecretEncryptor.java","lines":[151,151],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/digests/MD5Digest.java","lines":[26,26],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/digests/SHA1Digest.java","lines":[29,29],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/macs/HMac.java","lines":[82,82],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/signers/RSADigestSigner.java","lines":[68,68],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/signers/RSADigestSigner.java","lines":[74,74],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/signers/PSSSigner.java","lines":[118,118],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/signers/X931Signer.java","lines":[60,60],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/signers/ISO9796d2Signer.java","lines":[56,56],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/signers/DSASigner.java","lines":[31,31],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/signers/ECDSASigner.java","lines":[37,37],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/signers/Ed25519Signer.java","lines":[23,23],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/signers/Ed25519phSigner.java","lines":[22,22],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/signers/SM2Signer.java","lines":[59,59],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/encodings/OAEPEncoding.java","lines":[43,43],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/encodings/PKCS1Encoding.java","lines":[52,52],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/encodings/ISO9796d1Encoding.java","lines":[35,35],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/generators/RSAKeyPairGenerator.java","lines":[36,36],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/generators/DSAKeyPairGenerator.java","lines":[41,41],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/generators/Ed25519KeyPairGenerator.java","lines":[26,26],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/generators/X25519KeyPairGenerator.java","lines":[26,26],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/hpke/DHKEM.java","lines":[109,109],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/util/DigestFactory.java","lines":[122,122],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/util/DigestFactory.java","lines":[132,132],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/generators/MGF1BytesGenerator.java","lines":[23,23],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/crypto/generators/PKCS5S1ParametersGenerator.java","lines":[28,28],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jcajce/provider/digest/MD5.java","lines":[27,27],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jcajce/provider/digest/SHA1.java","lines":[28,28],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jcajce/provider/asymmetric/dsa/DSASigner.java","lines":[169,169],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jcajce/provider/asymmetric/dsa/KeyPairGeneratorSpi.java","lines":[155,155],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/SignatureSpi.java","lines":[69,69],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/KeyAgreementSpi.java","lines":[351,351],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/IESCipher.java","lines":[512,512],"algorithm":"ECDH","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/GMSignatureSpi.java","lines":[200,200],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jcajce/provider/asymmetric/ec/GMCipherSpi.java","lines":[364,364],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jcajce/provider/asymmetric/edec/KeyAgreementSpi.java","lines":[171,171],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jcajce/provider/asymmetric/edec/KeyAgreementSpi.java","lines":[182,182],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jcajce/provider/asymmetric/edec/SignatureSpi.java","lines":[129,129],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jcajce/provider/asymmetric/edec/SignatureSpi.java","lines":[136,136],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/CipherSpi.java","lines":[340,340],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/DigestSignatureSpi.java","lines":[259,259],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/KeyPairGeneratorSpi.java","lines":[98,98],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jcajce/provider/asymmetric/rsa/X931SignatureSpi.java","lines":[31,31],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jcajce/provider/keystore/bc/BcKeyStoreSpi.java","lines":[924,924],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```