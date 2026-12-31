I traced reachability by hand, so it is a static estimate and not a computed call graph. Spring wires the application together, which makes a full call graph infeasible here.

**How I decided:**
- I scanned the dependency source for crypto calls that name RSA, DSA, EC, Ed25519, X25519, MD5 or SHA-1.
- For each hit I looked for a caller chain from code the server runs: Spring Boot startup, the Tomcat web server, and the persistence, queue, storage and AI modules that `app/server/build.gradle` includes.
- I marked a use "reachable" when a chain exists, even if a configuration setting decides whether it runs. I marked it "unreachable" when I found no caller on the server's path.

**Reachable:**
- **Startup and web server:** SHA-1 in Spring Boot's `ApplicationTemp`, which Tomcat's session store directory uses.
- **Persistence:**
  - PostgreSQL MD5 password authentication.
  - MySQL SHA-1 password scrambling and RSA public-key parsing.
  - MD5 in the SQLite native-library loader.
  - MD5 in the Cassandra driver's `UUIDs` (the app calls `UUIDs.timeBased` and `UUIDs.startOf`) and in its RandomPartitioner token hash.
  - MD5 in the MongoDB driver's native authentication hash.
  - SHA-1 in Redisson's script cache, which `RedisLock` reaches.
- **Cloud and HTTP clients:**
  - MD5 checksums in the AWS SQS and `awssdk` utils.
  - MD5 in Azure storage upload.
  - MD5 in the HTTP client NTLM engines (httpclient 4 and 5).
  - Google RSA key parsing and RS256 signing, reached through the Gemini credentials.

**Unreachable:** the remaining hits. I found no caller from the server's path for these:
- Netty websocket handshakes, the NATS websocket handshake, and Netty `SslContext` key parsing.
- Kafka's OAuth assertion signing and the RabbitMQ PEM reader.
- The gRPC certificate utilities, the Spring Security RSA helpers, and Tomcat's certificate debug output and PEM key decryption.
- The Log4j `NameUtil.md5`, Jedis sharded hashing, and pdfbox encryption digests.
- Redisson priority queue and sorted set, and the Cassandra `PagingState`.
- The Google ID-token verifiers and the SHA-1 and ES256 signature helpers in `google-http-client`.
- The Bouncy Castle OCSP and DSA code, the GraalVM Python `CertUtils`, and Spring MVC `ContentVersionStrategy`.
- The MySQL client-side signing and private-key parsing.

**Not claimed:**
- I left out Conscrypt's provider registration table, which registers algorithm names but calls nothing.
- I left out Guava's `Hashing` constants, which only construct hash-function objects, and I found no call to `Hashing.md5` or `Hashing.sha1`.
- I did not claim Spring Boot's PEM key parser, because its algorithm is chosen at runtime.

```json
{"claims": [
{"component":"org.springframework.boot/spring-boot@4.1.1","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[204,204],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.postgresql/postgresql@42.7.13","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.postgresql/postgresql@42.7.13","file":"org/postgresql/util/PasswordUtil.java","lines":[121,121],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/Security.java","lines":[90,90],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[255,255],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[310,310],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[319,319],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"org.xerial/sqlite-jdbc@3.53.2.1","file":"org/sqlite/SQLiteJDBCLoader.java","lines":[139,139],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.datastax.cassandra/cassandra-driver-core@3.10.2","file":"com/datastax/driver/core/utils/UUIDs.java","lines":[124,124],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.datastax.cassandra/cassandra-driver-core@3.10.2","file":"com/datastax/driver/core/Token.java","lines":[566,566],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.datastax.cassandra/cassandra-driver-core@3.10.2","file":"com/datastax/driver/core/PagingState.java","lines":[88,88],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.mongodb/mongodb-driver-core@5.8.1","file":"com/mongodb/internal/HexUtils.java","lines":[54,54],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/connection/ServiceManager.java","lines":[371,371],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/RedissonPriorityQueue.java","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/RedissonSortedSet.java","lines":[138,138],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"software.amazon.awssdk/sqs@2.31.68","file":"software/amazon/awssdk/services/sqs/internal/MessageMD5ChecksumInterceptor.java","lines":[243,243],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"software.amazon.awssdk/utils@2.51.2","file":"software/amazon/awssdk/utils/Md5Utils.java","lines":[47,47],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"software.amazon.awssdk/utils@2.51.2","file":"software/amazon/awssdk/utils/Md5Utils.java","lines":[80,80],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.azure/azure-storage-common@12.24.1","file":"com/azure/storage/common/implementation/UploadUtils.java","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.apache.httpcomponents.client5/httpclient5@5.6.4","file":"org/apache/hc/client5/http/impl/auth/NTLMEngineImpl.java","lines":[1828,1828],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.apache.httpcomponents/httpclient@4.5.14","file":"org/apache/http/impl/auth/NTLMEngineImpl.java","lines":[1848,1848],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[119,119],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[124,124],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[129,129],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[134,134],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[399,399],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[411,411],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[415,415],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.google.oauth-client/google-oauth-client@1.35.0","file":"com/google/api/client/auth/openidconnect/IdTokenVerifier.java","lines":[675,675],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.oauth-client/google-oauth-client@1.35.0","file":"com/google/api/client/auth/openidconnect/IdTokenVerifier.java","lines":[687,687],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.google.oauth-client/google-oauth-client@1.35.0","file":"com/google/api/client/auth/openidconnect/IdTokenVerifier.java","lines":[691,691],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"org.apache.kafka/kafka-clients@4.2.1","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java","lines":[82,82],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.apache.kafka/kafka-clients@4.2.1","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"org.apache.kafka/kafka-clients@4.2.1","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java","lines":[90,90],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"com.rabbitmq/amqp-client@5.38.0","file":"com/rabbitmq/client/PemReader.java","lines":[205,205],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.rabbitmq/amqp-client@5.38.0","file":"com/rabbitmq/client/PemReader.java","lines":[212,212],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.rabbitmq/amqp-client@5.38.0","file":"com/rabbitmq/client/PemReader.java","lines":[219,219],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"io.grpc/grpc-util@1.83.1","file":"io/grpc/util/CertificateUtils.java","lines":[85,85],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.grpc/grpc-util@1.83.1","file":"io/grpc/util/CertificateUtils.java","lines":[88,88],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.17.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1296,1296],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.17.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1299,1299],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.17.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1302,1302],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-codec-http@4.2.17.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[37,37],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-codec-http@4.2.17.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"io.nats/jnats@2.27.0","file":"io/nats/client/support/WebSocket.java","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.apache.tomcat.embed/tomcat-embed-core@11.0.25","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[677,677],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.apache.tomcat.embed/tomcat-embed-core@11.0.25","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[591,591],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.logging.log4j/log4j-core@2.25.5","file":"org/apache/logging/log4j/core/util/NameUtil.java","lines":[59,59],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"redis.clients/jedis@7.4.1","file":"redis/clients/jedis/util/Hashing.java","lines":[24,24],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.pdfbox/pdfbox@3.0.5","file":"org/apache/pdfbox/pdmodel/encryption/MessageDigests.java","lines":[39,39],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.pdfbox/pdfbox@3.0.5","file":"org/apache/pdfbox/pdmodel/encryption/MessageDigests.java","lines":[55,55],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-core@7.1.1","file":"org/springframework/security/converter/RsaKeyConverters.java","lines":[154,154],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[93,93],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[156,156],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[249,249],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/KeyStoreKeyFactory.java","lines":[89,89],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework/spring-webmvc@7.0.9","file":"org/springframework/web/servlet/resource/ContentVersionStrategy.java","lines":[45,45],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jce/provider/ProvOcspRevocationChecker.java","lines":[520,520],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jce/provider/ProvOcspRevocationChecker.java","lines":[572,572],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.bouncycastle/bcprov-lts8on@2.73.13","file":"org/bouncycastle/jce/provider/CertPathValidatorUtilities.java","lines":[1212,1212],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"org.graalvm.python/python-language@25.0.5","file":"com/oracle/graal/python/builtins/objects/ssl/CertUtils.java","lines":[881,881],"algorithm":"RSA","what":"key","verdict":"unreachable"}
]}
```