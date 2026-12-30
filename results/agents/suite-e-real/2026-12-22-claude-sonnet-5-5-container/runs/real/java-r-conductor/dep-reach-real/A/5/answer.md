I found 55 uses of RSA, DSA, EC, MD5 and SHA-1 in the dependencies. I rated 19 reachable and 36 unreachable. I did not trace every call path in full. Each rating rests on whether the application's code imports or calls the dependency and whether the use sits on a normal runtime path of that library.

**Reachable (19)**
- Embedded Tomcat session handling in Spring Boot (`ApplicationTemp`) takes a SHA-1 of the application directory.
- Redisson's `calcSHA` takes a SHA-1 of its Lua scripts. The Redis lock module uses Redisson.
- The Cassandra driver's `UUIDs.makeNode` takes an MD5 when the class initialises. The Cassandra rate-limiting code calls `UUIDs`.
- The PostgreSQL driver uses MD5 in password authentication.
- The MySQL driver uses SHA-1 for password scrambling. It also loads an RSA key and signs with SHA256withRSA in its RSA password-encryption path.
- The SQLite JDBC loader takes an MD5 of the native library.
- The MongoDB driver's `HexUtils` takes an MD5.
- The AWS SQS checksum interceptor, `Md5Utils` and the AWS SDK checksum stages use MD5.
- Azure blob upload uses MD5.
- The GCS client uses MD5 when it creates a blob. It uses RSA key loading and SHA256withRSA signing for signed URLs, through `SecurityUtils`.
- PDFBox's `MessageDigests` supplies MD5 and SHA-1 for PDF decryption. The AI module loads PDFs with `Loader.loadPDF`. This one is conditional, because it only runs for encrypted PDFs.

**Unreachable (36)**
- In these cases the application never calls the code, or the code only runs under a configuration the application doesn't use. They are:
  - the Redisson sorted-set and priority-queue classes;
  - Jedis `Hashing`, log4j `NameUtil` and the NTLM engines;
  - the Netty websocket and SSL key parsers;
  - the NATS websocket handshake;
  - the Kafka, RabbitMQ and gRPC PEM key readers;
  - the Google token verifiers;
  - the Spring Security RSA helpers;
  - Tomcat's certificate fingerprint logging and PEM parsing;
  - the SQLite and PostgreSQL password helpers;
  - the GraalVM Python SSL code;
  - the BouncyCastle OCSP and DSA code.
- Two Spring `DigestUtils` MD5 call sites are also unreachable: the web resource version strategies. The Spring Data `DefaultRedisScript` SHA-1 is unreachable too.
- Guava's `Hashing` constants are only definitions. The `SecurityUtils` SHA1withRSA and ECDSA signatures and the second GCS `md5` call (the offset overload) are also unreachable.

The list covers literal algorithm-name call sites. Uses that take the algorithm from a variable are not listed. Examples are the MongoDB SCRAM-SHA-1 digest and HttpClient's Digest authentication.

```json
{"claims": [
{"component":"org.springframework.boot/spring-boot@4.1.1","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[204,204],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/connection/ServiceManager.java","lines":[371,371],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"com.datastax.cassandra/cassandra-driver-core@3.10.2","file":"com/datastax/driver/core/utils/UUIDs.java","lines":[124,124],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.postgresql/postgresql@42.7.13","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/Security.java","lines":[90,90],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[255,255],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[310,310],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[319,319],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"org.xerial/sqlite-jdbc@3.53.2.1","file":"org/sqlite/SQLiteJDBCLoader.java","lines":[139,139],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.mongodb/mongodb-driver-core@5.8.1","file":"com/mongodb/internal/HexUtils.java","lines":[54,54],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"software.amazon.awssdk/sqs@2.31.68","file":"software/amazon/awssdk/services/sqs/internal/MessageMD5ChecksumInterceptor.java","lines":[243,243],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"software.amazon.awssdk/utils@2.51.2","file":"software/amazon/awssdk/utils/Md5Utils.java","lines":[47,47],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"software.amazon.awssdk/utils@2.51.2","file":"software/amazon/awssdk/utils/Md5Utils.java","lines":[80,80],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.azure/azure-storage-common@12.24.1","file":"com/azure/storage/common/implementation/UploadUtils.java","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.google.cloud/google-cloud-storage@2.36.1","file":"com/google/cloud/storage/StorageImpl.java","lines":[156,156],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[119,119],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[129,129],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"org.apache.pdfbox/pdfbox@3.0.5","file":"org/apache/pdfbox/pdmodel/encryption/MessageDigests.java","lines":[39,39],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.apache.pdfbox/pdfbox@3.0.5","file":"org/apache/pdfbox/pdmodel/encryption/MessageDigests.java","lines":[55,55],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/RedissonPriorityQueue.java","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/RedissonSortedSet.java","lines":[138,138],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.postgresql/postgresql@42.7.13","file":"org/postgresql/util/PasswordUtil.java","lines":[121,121],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[124,124],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[134,134],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"com.google.cloud/google-cloud-storage@2.36.1","file":"com/google/cloud/storage/StorageImpl.java","lines":[173,173],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.grpc/grpc-util@1.83.1","file":"io/grpc/util/CertificateUtils.java","lines":[85,85],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.grpc/grpc-util@1.83.1","file":"io/grpc/util/CertificateUtils.java","lines":[88,88],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[399,399],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[415,415],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.google.oauth-client/google-oauth-client@1.35.0","file":"com/google/api/client/auth/openidconnect/IdTokenVerifier.java","lines":[675,675],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.oauth-client/google-oauth-client@1.35.0","file":"com/google/api/client/auth/openidconnect/IdTokenVerifier.java","lines":[691,691],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"org.apache.logging.log4j/log4j-core@2.25.5","file":"org/apache/logging/log4j/core/util/NameUtil.java","lines":[59,59],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.httpcomponents.client5/httpclient5@5.6.4","file":"org/apache/hc/client5/http/impl/auth/NTLMEngineImpl.java","lines":[1828,1828],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.httpcomponents/httpclient@4.5.14","file":"org/apache/http/impl/auth/NTLMEngineImpl.java","lines":[1848,1848],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"redis.clients/jedis@7.4.1","file":"redis/clients/jedis/util/Hashing.java","lines":[24,24],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.tomcat.embed/tomcat-embed-core@11.0.25","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[677,677],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.apache.tomcat.embed/tomcat-embed-core@11.0.25","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[591,591],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-codec-http@4.2.17.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[37,37],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-codec-http@4.2.17.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.17.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1296,1296],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.17.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1299,1299],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.17.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1302,1302],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"io.nats/jnats@2.27.0","file":"io/nats/client/support/WebSocket.java","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.apache.kafka/kafka-clients@4.2.1","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java","lines":[82,82],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.apache.kafka/kafka-clients@4.2.1","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"org.apache.kafka/kafka-clients@4.2.1","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java","lines":[90,90],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"com.rabbitmq/amqp-client@5.38.0","file":"com/rabbitmq/client/PemReader.java","lines":[205,205],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.rabbitmq/amqp-client@5.38.0","file":"com/rabbitmq/client/PemReader.java","lines":[212,212],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.rabbitmq/amqp-client@5.38.0","file":"com/rabbitmq/client/PemReader.java","lines":[219,219],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-core@7.1.1","file":"org/springframework/security/converter/RsaKeyConverters.java","lines":[154,154],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[156,156],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"org.springframework/spring-webmvc@7.0.9","file":"org/springframework/web/servlet/resource/ContentVersionStrategy.java","lines":[45,45],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.data/spring-data-redis@4.1.1","file":"org/springframework/data/redis/core/script/DefaultRedisScript.java","lines":[90,90],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jce/provider/ProvOcspRevocationChecker.java","lines":[520,520],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jce/provider/CertPathValidatorUtilities.java","lines":[1212,1212],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"org.graalvm.python/python-language@25.0.5","file":"com/oracle/graal/python/builtins/objects/ssl/CertUtils.java","lines":[881,881],"algorithm":"RSA","what":"key","verdict":"unreachable"}
]}
```