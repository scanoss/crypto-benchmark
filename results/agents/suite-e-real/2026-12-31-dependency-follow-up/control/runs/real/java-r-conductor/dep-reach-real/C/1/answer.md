I couldn't build a full call graph. The scanner inventory came back empty, so I found the uses by searching the dependency source for `getInstance("…")` calls. I judged reachability from the app's build file and from how the app uses each library. Only the verdicts for the Redisson, SQLite loader, Spring Boot and AWS SDK uses rest on a confirmed call chain or confirmed use. The others are judgments from the app's configuration and its use of the libraries, and I didn't confirm them with a call-chain trace. I may have missed uses that name the algorithm through a constant or a helper. Elliptic-curve uses are limited to key and signature factories. I found no Ed25519 or X25519 calls, only cipher-suite name lists, which I did not count.

**Reachable**
- **MySQL driver:** `Security.java:90` is SHA-1 password scrambling. `ExportControlled.java` uses RSA at lines 255, 310 and 319. The `mysql-persistence` module pulls in this driver.
- **PostgreSQL driver:** `MD5Digest.java:33` and `PasswordUtil.java:121` are MD5. `ConnectionFactoryImpl` calls them.
- **Redisson:** `ServiceManager.java:371` computes a SHA-1 of Lua scripts. Redisson comes in through `redis-lock`.
- **SQLite JDBC:** `SQLiteJDBCLoader.java:139` is an MD5 checksum used when the driver loads.
- **Spring Boot:** `ApplicationTemp.java:204` is SHA-1. Spring Boot startup uses it.
- **AWS SDK:** `Md5Utils.java:47` and `Md5Utils.java:80` are MD5. The SQS MD5 interceptor uses them, and `awssqs-event-queue` is in the server.
- **Google auth:** `SecurityUtils.java` has RSA at lines 119 and 129. Gemini uses `GoogleCredentials`, which signs with RSA.

**Unreachable**
- Tomcat:
  - `AbstractEndpoint.java:677` is a SHA-1 certificate fingerprint written to a log. It only runs for a TLS connector.
  - `PEMFile.java:591` is MD5.
- Netty: `WebSocketUtil.java:37` (MD5) and `:52` (SHA-1) belong to WebSocket handshakes. `SslContext.java:1296`, `:1299` and `:1302` parse RSA, DSA and EC keys from PEM files.
- Other libraries:
  - NATS `WebSocket.java:133`.
  - PDFBox `MessageDigests.java:39` and `:55`. The app only creates PDFs and never encrypts them.
  - log4j `NameUtil.java:59`.
  - Kafka `AssertionUtils.java` at lines 82, 88 and 90, which belong to the OAuth path.
  - RabbitMQ `PemReader.java` at lines 205, 212 and 219.
  - gRPC `CertificateUtils.java:85` and `:88`.
  - Jedis `Hashing.java:24`.
  - Azure `UploadUtils.java:165`.
  - Cassandra `PagingState.java:88`, `Token.java:566` and `UUIDs.java:124`.
  - `TokenVerifier.java:399`, `:411` and `:415` in google-auth, and `IdTokenVerifier.java:675`, `:687` and `:691` in google-oauth-client.
  - `SecurityUtils.java:124` (SHA-1 with RSA) and `:134` (ECDSA).
  - NTLM in httpclient5 at line 1828 and httpclient4 at line 1848.
  - MongoDB `HexUtils.java:54`.
  - `RedissonPriorityQueue.java:128` and `RedissonSortedSet.java:138`.
  - Spring Security `RsaKeyConverters`, `KeyStoreKeyFactory` and `RsaKeyHelper`.

```json
{"claims": [
{"component":"com.mysql:mysql-connector-j","file":"com/mysql/cj/protocol/Security.java","lines":[90,90],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"com.mysql:mysql-connector-j","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[255,255],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.mysql:mysql-connector-j","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[310,310],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.mysql:mysql-connector-j","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[319,319],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"org.postgresql:postgresql","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.postgresql:postgresql","file":"org/postgresql/util/PasswordUtil.java","lines":[121,121],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.redisson:redisson","file":"org/redisson/connection/ServiceManager.java","lines":[371,371],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.xerial:sqlite-jdbc","file":"org/sqlite/SQLiteJDBCLoader.java","lines":[139,139],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.springframework.boot:spring-boot","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[204,204],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"software.amazon.awssdk:utils","file":"software/amazon/awssdk/utils/Md5Utils.java","lines":[47,47],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"software.amazon.awssdk:utils","file":"software/amazon/awssdk/utils/Md5Utils.java","lines":[80,80],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.google.http-client:google-http-client","file":"com/google/api/client/util/SecurityUtils.java","lines":[119,119],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.google.http-client:google-http-client","file":"com/google/api/client/util/SecurityUtils.java","lines":[129,129],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"com.google.http-client:google-http-client","file":"com/google/api/client/util/SecurityUtils.java","lines":[124,124],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"com.google.http-client:google-http-client","file":"com/google/api/client/util/SecurityUtils.java","lines":[134,134],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"org.apache.tomcat.embed:tomcat-embed-core","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[677,677],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.apache.tomcat.embed:tomcat-embed-core","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[591,591],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.netty:netty-codec-http","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[37,37],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.netty:netty-codec-http","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"io.netty:netty-handler","file":"io/netty/handler/ssl/SslContext.java","lines":[1296,1296],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.netty:netty-handler","file":"io/netty/handler/ssl/SslContext.java","lines":[1299,1299],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"io.netty:netty-handler","file":"io/netty/handler/ssl/SslContext.java","lines":[1302,1302],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"io.nats:jnats","file":"io/nats/client/support/WebSocket.java","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.apache.pdfbox:pdfbox","file":"org/apache/pdfbox/pdmodel/encryption/MessageDigests.java","lines":[39,39],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.pdfbox:pdfbox","file":"org/apache/pdfbox/pdmodel/encryption/MessageDigests.java","lines":[55,55],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.apache.logging.log4j:log4j-core","file":"org/apache/logging/log4j/core/util/NameUtil.java","lines":[59,59],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.kafka:kafka-clients","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java","lines":[82,82],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.apache.kafka:kafka-clients","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"org.apache.kafka:kafka-clients","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java","lines":[90,90],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"com.rabbitmq:amqp-client","file":"com/rabbitmq/client/PemReader.java","lines":[205,205],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.rabbitmq:amqp-client","file":"com/rabbitmq/client/PemReader.java","lines":[212,212],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.rabbitmq:amqp-client","file":"com/rabbitmq/client/PemReader.java","lines":[219,219],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"io.grpc:grpc-util","file":"io/grpc/util/CertificateUtils.java","lines":[85,85],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.grpc:grpc-util","file":"io/grpc/util/CertificateUtils.java","lines":[88,88],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"redis.clients:jedis","file":"redis/clients/jedis/util/Hashing.java","lines":[24,24],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.azure:azure-storage-common","file":"com/azure/storage/common/implementation/UploadUtils.java","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.datastax.cassandra:cassandra-driver-core","file":"com/datastax/driver/core/PagingState.java","lines":[88,88],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.datastax.cassandra:cassandra-driver-core","file":"com/datastax/driver/core/Token.java","lines":[566,566],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.datastax.cassandra:cassandra-driver-core","file":"com/datastax/driver/core/utils/UUIDs.java","lines":[124,124],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.google.auth:google-auth-library-oauth2-http","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[399,399],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.auth:google-auth-library-oauth2-http","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[411,415],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.google.oauth-client:google-oauth-client","file":"com/google/api/client/auth/openidconnect/IdTokenVerifier.java","lines":[675,675],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.oauth-client:google-oauth-client","file":"com/google/api/client/auth/openidconnect/IdTokenVerifier.java","lines":[687,691],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"org.apache.httpcomponents.client5:httpclient5","file":"org/apache/hc/client5/http/impl/auth/NTLMEngineImpl.java","lines":[1828,1828],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.httpcomponents:httpclient","file":"org/apache/http/impl/auth/NTLMEngineImpl.java","lines":[1848,1848],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.mongodb:mongodb-driver-core","file":"com/mongodb/internal/HexUtils.java","lines":[54,54],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.redisson:redisson","file":"org/redisson/RedissonPriorityQueue.java","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.redisson:redisson","file":"org/redisson/RedissonSortedSet.java","lines":[138,138],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.security:spring-security-crypto","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[156,156],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"}
]}
```