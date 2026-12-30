I couldn't trace every dependency call path, so this list is partial and its reachability verdicts are judgments, not a full call-graph result. I read the dependency sources with grep and checked callers in `app/` and in the dependencies by hand.

**Method.** I treated a use as reachable when `app/` code, or something it pulls in at startup, calls a path to it. Everything in `app/server/build.gradle` is linked into the entry point. That includes MySQL, Postgres, Cassandra, Redis/Redisson, SQS, Azure Blob, GCS, Kafka, AMQP, NATS, pdfbox and Spring Boot with embedded Tomcat. Where a use is reachable only if an optional feature such as TLS or NTLM is configured, I marked it unreachable.

**What I left out.**
- **Dynamic algorithm choice:** calls where the algorithm comes from a variable (`DigestUtils.getDigest`, Spring `DigestUtils`, the digest-auth schemes, `PemPrivateKeyParser`) aren't claimed.
- **Large providers:** BouncyCastle, Conscrypt and the GraalVM Python `hashlib`/`ssl` modules are not claimed, because their provider code has hundreds of sites. `app/` has no import of BouncyCastle or Conscrypt.

**Reachable**
- **Spring Boot:** `ApplicationTemp` uses SHA-1 to name the web server's temp directory.
- **MySQL:** native-password auth (`scramble411`) uses SHA-1. `ExportControlled` uses RSA for password encryption (key factory, OAEP cipher) and a SHA256withRSA signature.
- **Postgres:** `MD5Digest` is called from `ConnectionFactoryImpl` for MD5 authentication.
- **Cassandra:** `UUIDs.makeNode` uses MD5 and is called through `UUIDs.timeBased()` in `CassandraRateLimitingDAO`. The RandomPartitioner `Token` code also uses MD5.
- **Redisson:** `ServiceManager.calcSHA` uses SHA-1 and is called from `CommandAsyncService` and `CommandBatchService`, which `RedisLock` uses.
- **AWS SDK:** SQS message checksums and `Md5Utils` use MD5.
- **Azure:** `UploadUtils.computeMd5` uses MD5 and is called from `BlobAsyncClient`.
- **PDFBox:** `PageText` calls `Loader.loadPDF`, which can reach the MD5 digest in `MessageDigests`.
- **Google auth:** RSA key parsing and SHA256withRSA signing, used by the GCS storage path.

**Unreachable**
- **SQLite:** `SQLiteJDBCLoader.md5sum` is only referenced in comments.
- **Postgres:** `PasswordUtil` MD5 is a utility the driver never calls itself.
- **PDFBox:** the SHA-1 digest is used only by public-key encryption.
- **Cassandra:** `PagingState` MD5 runs only if the app calls `ExecutionInfo.getPagingState`, and it doesn't.
- **Redis:** Jedis `Hashing` MD5 has no callers. `DefaultRedisScript` SHA-1 has no caller in `app/`.
- **Netty:** the websocket handshake MD5/SHA-1 and NATS `WebSocket` SHA-1 are not used.
- **Tomcat:** certificate-debug SHA-1 and PEM MD5 run only with TLS configured.
- **Other:** NTLM MD5 in httpclient 4 and 5, Log4j `NameUtil.md5`, Mongo `hexMD5`, MySQL SCRAM-SHA-1, Google OIDC and `TokenVerifier` key parsing, RabbitMQ `PemReader`, Kafka `AssertionUtils`, gRPC `CertificateUtils`, Netty `SslContext` key parsing, and Spring Security `RsaKeyHelper` are not called.

```json
{"claims": [
{"component":"org.springframework.boot/spring-boot@4.1.1","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[204,204],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/Security.java","lines":[90,90],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[255,255],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[264,264],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[310,310],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[319,319],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"org.postgresql/postgresql@42.7.13","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.postgresql/postgresql@42.7.13","file":"org/postgresql/util/PasswordUtil.java","lines":[121,121],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.datastax.cassandra/cassandra-driver-core@3.10.2","file":"com/datastax/driver/core/utils/UUIDs.java","lines":[124,124],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.datastax.cassandra/cassandra-driver-core@3.10.2","file":"com/datastax/driver/core/Token.java","lines":[566,566],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.datastax.cassandra/cassandra-driver-core@3.10.2","file":"com/datastax/driver/core/PagingState.java","lines":[88,88],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/connection/ServiceManager.java","lines":[371,371],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/RedissonPriorityQueue.java","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/RedissonSortedSet.java","lines":[138,138],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"software.amazon.awssdk/utils@2.51.2","file":"software/amazon/awssdk/utils/Md5Utils.java","lines":[47,47],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"software.amazon.awssdk/utils@2.51.2","file":"software/amazon/awssdk/utils/Md5Utils.java","lines":[80,80],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"software.amazon.awssdk/sqs@2.31.68","file":"software/amazon/awssdk/services/sqs/internal/MessageMD5ChecksumInterceptor.java","lines":[243,243],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.azure/azure-storage-common@12.24.1","file":"com/azure/storage/common/implementation/UploadUtils.java","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.apache.pdfbox/pdfbox@3.0.5","file":"org/apache/pdfbox/pdmodel/encryption/MessageDigests.java","lines":[39,39],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.apache.pdfbox/pdfbox@3.0.5","file":"org/apache/pdfbox/pdmodel/encryption/MessageDigests.java","lines":[55,55],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[119,119],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[124,124],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[129,129],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[134,134],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/ServiceAccountCredentials.java","lines":[844,844],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/ServiceAccountJwtAccessCredentials.java","lines":[453,453],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[399,399],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[415,415],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.google.oauth-client/google-oauth-client@1.35.0","file":"com/google/api/client/auth/openidconnect/IdTokenVerifier.java","lines":[675,675],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.oauth-client/google-oauth-client@1.35.0","file":"com/google/api/client/auth/openidconnect/IdTokenVerifier.java","lines":[691,691],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"org.xerial/sqlite-jdbc@3.53.2.1","file":"org/sqlite/SQLiteJDBCLoader.java","lines":[139,139],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"redis.clients/jedis@7.4.1","file":"redis/clients/jedis/util/Hashing.java","lines":[24,24],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.data/spring-data-redis@4.1.1","file":"org/springframework/data/redis/core/script/DefaultRedisScript.java","lines":[90,90],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-codec-http@4.2.17.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[37,37],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-codec-http@4.2.17.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"io.nats/jnats@2.27.0","file":"io/nats/client/support/WebSocket.java","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.apache.tomcat.embed/tomcat-embed-core@11.0.25","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[677,677],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.apache.tomcat.embed/tomcat-embed-core@11.0.25","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[591,591],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.logging.log4j/log4j-core@2.25.5","file":"org/apache/logging/log4j/core/util/NameUtil.java","lines":[59,59],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.httpcomponents.client5/httpclient5@5.6.4","file":"org/apache/hc/client5/http/impl/auth/NTLMEngineImpl.java","lines":[1828,1828],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.httpcomponents/httpclient@4.5.14","file":"org/apache/http/impl/auth/NTLMEngineImpl.java","lines":[1848,1848],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.mongodb/mongodb-driver-core@5.8.1","file":"com/mongodb/internal/HexUtils.java","lines":[54,54],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/sasl/ScramSha1SaslClient.java","lines":[81,81],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"com.rabbitmq/amqp-client@5.38.0","file":"com/rabbitmq/client/PemReader.java","lines":[205,205],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.rabbitmq/amqp-client@5.38.0","file":"com/rabbitmq/client/PemReader.java","lines":[212,212],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.rabbitmq/amqp-client@5.38.0","file":"com/rabbitmq/client/PemReader.java","lines":[219,219],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"org.apache.kafka/kafka-clients@4.2.1","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java","lines":[82,82],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.apache.kafka/kafka-clients@4.2.1","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"org.apache.kafka/kafka-clients@4.2.1","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java","lines":[90,90],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"io.grpc/grpc-util@1.83.1","file":"io/grpc/util/CertificateUtils.java","lines":[85,85],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.grpc/grpc-util@1.83.1","file":"io/grpc/util/CertificateUtils.java","lines":[88,88],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.17.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1296,1296],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.17.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1299,1299],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.17.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1302,1302],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[156,156],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[93,93],"algorithm":"RSA","what":"key","verdict":"unreachable"}
]}
```