I found 56 uses of RSA, DSA, EC, Ed25519, MD5 and SHA-1 in the dependencies, but the list is incomplete. Of the 56, I marked 17 reachable and 39 unreachable.

- **Not covered:** I did not enumerate the internals of BouncyCastle (`bcprov-lts8on`), GraalVM, Conscrypt or commons-codec. Those libraries have hundreds of algorithm-specific classes. I checked only the uses outside them, in the other dependencies.
- **How I judged reachability:** I did not build a full call graph. I traced callers and instantiation by grep. A use is "reachable" if the application, or framework wiring such as Spring Boot autoconfiguration or the JDBC drivers it loads, creates and runs the code containing it. It is "unreachable" if the code is only a library entry point or helper that nothing in the application or in other dependencies calls. That includes commented-out calls, and classes nothing instantiates, such as `NKey` auth handlers, Kafka JWT assertion code, and PEM key readers used only for TLS files.
- **Confidence:** Some calls are less certain than others. These are the MySQL RSA and `Signature` calls (`ExportControlled.java` lines 255, 310, 319), the Cassandra `Token.java` MD5 call, the Google SHA-256-with-RSA signature call, and the Spring MVC MD5 call. The Spring MVC call runs only if the content-version resource strategy is enabled.

**Reachable (17)**
- Spring Boot hashes the application path with SHA-1 (`ApplicationTemp.java` line 204).
- The MySQL driver uses SHA-1 for native-password scrambling and RSA for public-key password encryption and its OCI authentication.
- The PostgreSQL driver uses MD5 for password authentication.
- The MongoDB driver uses MD5 for native authentication and SHA-1 for SCRAM, through the vector-DB module.
- Redisson uses SHA-1 to hash scripts for `evalsha`.
- The AWS SDK uses MD5 for SQS message and S3 payload checksums.
- The Azure storage client computes an MD5 on uploads.
- The Cassandra driver uses MD5 for time-based UUID node IDs and for `RandomPartitioner` tokens.
- The Google HTTP client uses an RSA key factory and SHA-256-with-RSA signing for service-account credentials.
- Spring MVC hashes content with MD5 for content-version URLs.

**Unreachable (39)**
- The SQLite loader's MD5 helper is only referenced in comments.
- Jedis's MD5 hash function is never used.
- Jodd's MD5 and SHA-1 engines are not imported by anything.
- Redisson's priority-queue and sorted-set SHA-1 calls are never used.
- The PostgreSQL password-encoding helper is never called.
- The Cassandra paging-state MD5 is unused.
- The remaining unreachable uses are in these libraries:
  - NATS `NKey` Ed25519 signing
  - Kafka JWT-bearer RSA and ECDSA
  - RabbitMQ PEM readers
  - Netty SSL key factories
  - Netty WebSocket MD5 and SHA-1
  - PDFBox
  - Spring Security
  - gRPC util
  - Google token verifiers
  - Google HTTP client SHA-1-with-RSA and ECDSA
  - Spring WebFlux and Spring Data Redis
  - Log4j `NameUtil`

```json
{"claims": [
{"component":"org.springframework.boot/spring-boot","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[204,204],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j","file":"com/mysql/cj/protocol/Security.java","lines":[90,90],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[255,255],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[310,310],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[319,322],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"org.postgresql/postgresql","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.postgresql/postgresql","file":"org/postgresql/util/PasswordUtil.java","lines":[121,121],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.mongodb/mongodb-driver-core","file":"com/mongodb/internal/HexUtils.java","lines":[54,54],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.mongodb/mongodb-driver-core","file":"com/mongodb/internal/connection/ScramShaAuthenticator.java","lines":[255,255],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.redisson/redisson","file":"org/redisson/connection/ServiceManager.java","lines":[371,371],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.redisson/redisson","file":"org/redisson/RedissonPriorityQueue.java","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.redisson/redisson","file":"org/redisson/RedissonSortedSet.java","lines":[138,138],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"software.amazon.awssdk/utils","file":"software/amazon/awssdk/utils/Md5Utils.java","lines":[47,47],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"software.amazon.awssdk/utils","file":"software/amazon/awssdk/utils/Md5Utils.java","lines":[80,80],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"software.amazon.awssdk/sqs","file":"software/amazon/awssdk/services/sqs/internal/MessageMD5ChecksumInterceptor.java","lines":[243,243],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.azure/azure-storage-common","file":"com/azure/storage/common/implementation/UploadUtils.java","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.datastax.cassandra/cassandra-driver-core","file":"com/datastax/driver/core/utils/UUIDs.java","lines":[124,124],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.datastax.cassandra/cassandra-driver-core","file":"com/datastax/driver/core/Token.java","lines":[566,566],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.datastax.cassandra/cassandra-driver-core","file":"com/datastax/driver/core/PagingState.java","lines":[88,88],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.google.http-client/google-http-client","file":"com/google/api/client/util/SecurityUtils.java","lines":[119,119],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.google.http-client/google-http-client","file":"com/google/api/client/util/SecurityUtils.java","lines":[129,129],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"com.google.http-client/google-http-client","file":"com/google/api/client/util/SecurityUtils.java","lines":[124,124],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"com.google.http-client/google-http-client","file":"com/google/api/client/util/SecurityUtils.java","lines":[134,134],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"org.springframework/spring-webmvc","file":"org/springframework/web/servlet/resource/ContentVersionStrategy.java","lines":[45,45],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.springframework/spring-webflux","file":"org/springframework/web/reactive/resource/ContentVersionStrategy.java","lines":[52,52],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.data/spring-data-redis","file":"org/springframework/data/redis/core/script/DefaultRedisScript.java","lines":[90,90],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.xerial/sqlite-jdbc","file":"org/sqlite/SQLiteJDBCLoader.java","lines":[139,139],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"redis.clients/jedis","file":"redis/clients/jedis/util/Hashing.java","lines":[24,24],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.jodd/jodd-core","file":"jodd/util/DigestEngine.java","lines":[94,94],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.jodd/jodd-core","file":"jodd/util/DigestEngine.java","lines":[100,100],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.apache.logging.log4j/log4j-core","file":"org/apache/logging/log4j/core/util/NameUtil.java","lines":[59,59],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.pdfbox/pdfbox","file":"org/apache/pdfbox/pdmodel/encryption/MessageDigests.java","lines":[39,39],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.pdfbox/pdfbox","file":"org/apache/pdfbox/pdmodel/encryption/MessageDigests.java","lines":[55,55],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-codec-http","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[37,37],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-codec-http","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-handler","file":"io/netty/handler/ssl/SslContext.java","lines":[1296,1296],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-handler","file":"io/netty/handler/ssl/SslContext.java","lines":[1299,1299],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-handler","file":"io/netty/handler/ssl/SslContext.java","lines":[1302,1302],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"io.grpc/grpc-util","file":"io/grpc/util/CertificateUtils.java","lines":[85,85],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.grpc/grpc-util","file":"io/grpc/util/CertificateUtils.java","lines":[88,88],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.rabbitmq/amqp-client","file":"com/rabbitmq/client/PemReader.java","lines":[205,205],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.rabbitmq/amqp-client","file":"com/rabbitmq/client/PemReader.java","lines":[212,212],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.rabbitmq/amqp-client","file":"com/rabbitmq/client/PemReader.java","lines":[219,219],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"org.apache.kafka/kafka-clients","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java","lines":[82,82],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.apache.kafka/kafka-clients","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"org.apache.kafka/kafka-clients","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java","lines":[90,90],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"io.nats/jnats","file":"io/nats/client/NKey.java","lines":[644,649],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"io.nats/jnats","file":"io/nats/client/NKey.java","lines":[663,676],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[399,399],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[415,415],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.google.oauth-client/google-oauth-client","file":"com/google/api/client/auth/openidconnect/IdTokenVerifier.java","lines":[675,675],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.oauth-client/google-oauth-client","file":"com/google/api/client/auth/openidconnect/IdTokenVerifier.java","lines":[691,691],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[93,93],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[156,156],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto","file":"org/springframework/security/crypto/encrypt/KeyStoreKeyFactory.java","lines":[89,89],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-core","file":"org/springframework/security/converter/RsaKeyConverters.java","lines":[154,154],"algorithm":"RSA","what":"key","verdict":"unreachable"}
]}
```