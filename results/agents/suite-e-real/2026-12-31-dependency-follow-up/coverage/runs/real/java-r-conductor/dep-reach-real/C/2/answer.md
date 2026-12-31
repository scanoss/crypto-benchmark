I found 1 reachable use and 25 unreachable ones. The reachable one is the SHA-1 hash in Spring Boot's `ApplicationTemp`. The rest are unreachable, and only a few of those were traced to their callers. The list is probably not exhaustive.

The automated inventory scan failed (out of memory) and returned no findings. I relied on my own source search. I did not trace a full call graph from `Conductor.main`. I judged reachability from the default configuration in `application.properties` (SQLite storage, queue and indexing, `local_only` lock, no TLS) and from checking callers in a few cases.

**Reachable**
- **`ApplicationTemp.generateHash` (SHA-1):** Tomcat's `SessionStoreDirectory` calls `new ApplicationTemp().getDir("servlet-sessions")` by default. Spring Boot starts the embedded web server at startup, so this runs on the default path.

**Unreachable**
- **`SQLiteJDBCLoader.md5sum`:** it is package-private and nothing in the dependencies calls it.
- **`AbstractEndpoint.generateCertificateDebug`:** it only runs when a TLS certificate is configured and debug logging is on. No TLS is configured by default.
- **`NameUtil.md5` in log4j:** nothing calls it.
- **Redis, database and cloud drivers:** the Redis lock, Redis persistence, Postgres, MySQL, Cassandra, Google, Kafka, RabbitMQ, AWS SQS and S3, and MongoDB code is only used if the matching backend is enabled. The default configuration doesn't enable any of them.
- **Netty, gRPC and Spring Security:** the Netty and gRPC key parsing, and the Spring Security RSA helpers, only run when TLS or key material is configured.

Most of the unreachable uses are inferred from configuration. Only the `ApplicationTemp`, SQLite, `NameUtil`, Tomcat certificate-debug and Jedis cases were traced to their callers.

```json
{"claims": [
{"component": "org.springframework.boot/spring-boot@4.1.1", "file": "org/springframework/boot/system/ApplicationTemp.java", "lines": [204, 204], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "org.xerial/sqlite-jdbc@3.53.2.1", "file": "org/sqlite/SQLiteJDBCLoader.java", "lines": [139, 139], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.tomcat.embed/tomcat-embed-core@11.0.25", "file": "org/apache/tomcat/util/net/AbstractEndpoint.java", "lines": [677, 677], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.tomcat.embed/tomcat-embed-core@11.0.25", "file": "org/apache/tomcat/util/net/jsse/PEMFile.java", "lines": [591, 591], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.logging.log4j/log4j-core@2.25.5", "file": "org/apache/logging/log4j/core/util/NameUtil.java", "lines": [59, 59], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "redis.clients/jedis@7.4.1", "file": "redis/clients/jedis/util/Hashing.java", "lines": [24, 24], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.redisson/redisson@3.22.0", "file": "org/redisson/connection/ServiceManager.java", "lines": [371, 371], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.postgresql/postgresql@42.7.13", "file": "org/postgresql/util/MD5Digest.java", "lines": [33, 33], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.postgresql/postgresql@42.7.13", "file": "org/postgresql/util/PasswordUtil.java", "lines": [121, 121], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "com.mysql/mysql-connector-j@9.7.0", "file": "com/mysql/cj/protocol/Security.java", "lines": [90, 90], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "com.mysql/mysql-connector-j@9.7.0", "file": "com/mysql/cj/protocol/ExportControlled.java", "lines": [319, 319], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "com.datastax.cassandra/cassandra-driver-core@3.10.2", "file": "com/datastax/driver/core/Token.java", "lines": [566, 566], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "com.datastax.cassandra/cassandra-driver-core@3.10.2", "file": "com/datastax/driver/core/PagingState.java", "lines": [88, 88], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "software.amazon.awssdk/utils@2.51.2", "file": "software/amazon/awssdk/utils/Md5Utils.java", "lines": [47, 47], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "software.amazon.awssdk/sqs@2.31.68", "file": "software/amazon/awssdk/services/sqs/internal/MessageMD5ChecksumInterceptor.java", "lines": [243, 243], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "com.google.http-client/google-http-client@2.1.0", "file": "com/google/api/client/util/SecurityUtils.java", "lines": [124, 124], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "io.grpc/grpc-util@1.83.1", "file": "io/grpc/util/CertificateUtils.java", "lines": [85, 85], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "io.netty/netty-handler@4.2.17.Final", "file": "io/netty/handler/ssl/SslContext.java", "lines": [1296, 1296], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "io.netty/netty-codec-http@4.2.17.Final", "file": "io/netty/handler/codec/http/websocketx/WebSocketUtil.java", "lines": [52, 52], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.kafka/kafka-clients@4.2.1", "file": "org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java", "lines": [88, 88], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "com.rabbitmq/amqp-client@5.38.0", "file": "com/rabbitmq/client/PemReader.java", "lines": [205, 205], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "org.springframework.security/spring-security-crypto@7.1.1", "file": "org/springframework/security/crypto/encrypt/RsaKeyHelper.java", "lines": [156, 156], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "org.mongodb/mongodb-driver-core@5.8.1", "file": "com/mongodb/internal/HexUtils.java", "lines": [54, 54], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.pdfbox/pdfbox@3.0.5", "file": "org/apache/pdfbox/pdmodel/encryption/MessageDigests.java", "lines": [39, 39], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.httpcomponents.client5/httpclient5@5.6.4", "file": "org/apache/hc/client5/http/impl/auth/NTLMEngineImpl.java", "lines": [1828, 1828], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "io.nats/jnats@2.27.0", "file": "io/nats/client/support/WebSocket.java", "lines": [133, 133], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```