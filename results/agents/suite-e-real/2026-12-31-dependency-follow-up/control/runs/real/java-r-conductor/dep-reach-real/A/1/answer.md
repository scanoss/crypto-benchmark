This is a best-effort answer, not a full call-graph proof. I traced calls by reading the source: I grepped `deps/` for the algorithm uses, then checked who calls them from `app/`. I used the default configuration (SQLite persistence, plain HTTP Tomcat), and I counted a use as reachable when app code drives the library path that runs it.

**Reachable**
- **Google auth and HTTP client:** GCS storage calls `GoogleCredentials.fromStream`. That loads the service-account RSA private key (`OAuth2Utils` line 279, `SecurityUtils` line 119) and signs the token with SHA256withRSA (`SecurityUtils` line 129).
- **PostgreSQL driver:** the persistence module opens a `DataSource`, so the driver's MD5 password digest (`MD5Digest` line 33, `PasswordUtil` line 121) is on the connection path.
- **MySQL driver:** I treated its RSA password encryption (`ExportControlled` lines 255, 310 and 319) and SHA-1 scramble (`Security` line 90) as reachable. These run only when the server picks that authentication method.
- **Cassandra driver:** MD5 in `UUIDs` (line 124) and `PagingState` (line 88) is on the normal query path. The MD5 in `Token` line 566 is used only by the random partitioner, so I marked it unreachable.
- **MongoDB driver (vector DB):** SCRAM-SHA-1 hashing (`ScramShaAuthenticator` line 255) and the MD5 password digest in `HexUtils` (line 54).
- **Redisson (redis-lock):** the SHA-1 script hash in `ServiceManager` line 371.
- **AWS SDK:** MD5 in the SQS checksum interceptor (line 243) and in `Md5Utils` (lines 47 and 80, reached through `HttpChecksumStage`).

**Unreachable** (no path from `Conductor.main`, or only behind features that are off by default):
- `sqlite-jdbc` `md5sum`: its only caller is commented out.
- `ApplicationTemp` SHA-1: needs persistent sessions, which are off by default.
- Tomcat's SHA-1 certificate debug output, `PEMFile` MD5, and Spring MVC and WebFlux `ContentVersionStrategy` and `ShallowEtagHeaderFilter` MD5.
- Spring Data Redis `DefaultRedisScript` SHA-1: the app never uses `RedisScript`.
- Jedis `Hashing` MD5 and the Redisson priority-queue and sorted-set SHA-1.
- PDFBox MD5 and SHA-1: they are only used for encrypted PDFs.
- Google Cloud Storage `StorageImpl` MD5: the app uses `writer`, not `create`.
- The Google `getSha1WithRsa...` and `getEs256...` factory methods and the `TokenVerifier` and `IdTokenVerifier` key parsing.
- Kafka assertion signing, RabbitMQ `PemReader`, gRPC `CertificateUtils`, Netty `SslContext` and `WebSocketUtil`.
- Spring Security RSA helpers, Spring Boot `PemPrivateKeyParser`, `commons-codec` `Md5Crypt`, httpclient NTLM MD5, the nats websocket SHA-1, and the MySQL `ScramSha1SaslClient`.
- `OAuthHmacSigner` and log4j `NameUtil` MD5.

I left out entries that only name an algorithm without calling it: the Conscrypt provider tables, the Netty and Conscrypt signature-name lists, and the Guava `Hashing` constants. I also skipped `SHA1PRNG` random generators, since they are not SHA-1 hashing.

```json
{"claims": [
{"component": "com.google.http-client/google-http-client@2.1.0", "file": "com/google/api/client/util/SecurityUtils.java", "lines": [119, 119], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "com.google.http-client/google-http-client@2.1.0", "file": "com/google/api/client/util/SecurityUtils.java", "lines": [124, 124], "algorithm": "SHA-1", "what": "signature", "verdict": "unreachable"},
{"component": "com.google.http-client/google-http-client@2.1.0", "file": "com/google/api/client/util/SecurityUtils.java", "lines": [129, 129], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "com.google.http-client/google-http-client@2.1.0", "file": "com/google/api/client/util/SecurityUtils.java", "lines": [134, 134], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "com.google.auth/google-auth-library-oauth2-http@1.42.1", "file": "com/google/auth/oauth2/OAuth2Utils.java", "lines": [279, 279], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "com.google.auth/google-auth-library-oauth2-http@1.42.1", "file": "com/google/auth/oauth2/TokenVerifier.java", "lines": [399, 399], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "com.google.auth/google-auth-library-oauth2-http@1.42.1", "file": "com/google/auth/oauth2/TokenVerifier.java", "lines": [415, 415], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "com.google.oauth-client/google-oauth-client@1.35.0", "file": "com/google/api/client/auth/openidconnect/IdTokenVerifier.java", "lines": [675, 675], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "com.google.oauth-client/google-oauth-client@1.35.0", "file": "com/google/api/client/auth/openidconnect/IdTokenVerifier.java", "lines": [691, 691], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "com.google.cloud/google-cloud-storage@2.36.1", "file": "com/google/cloud/storage/StorageImpl.java", "lines": [156, 156], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "com.google.cloud/google-cloud-storage@2.36.1", "file": "com/google/cloud/storage/StorageImpl.java", "lines": [173, 173], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.postgresql/postgresql@42.7.13", "file": "org/postgresql/util/MD5Digest.java", "lines": [33, 33], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "org.postgresql/postgresql@42.7.13", "file": "org/postgresql/util/PasswordUtil.java", "lines": [121, 121], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "com.mysql/mysql-connector-j@9.7.0", "file": "com/mysql/cj/protocol/ExportControlled.java", "lines": [255, 255], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "com.mysql/mysql-connector-j@9.7.0", "file": "com/mysql/cj/protocol/ExportControlled.java", "lines": [310, 310], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "com.mysql/mysql-connector-j@9.7.0", "file": "com/mysql/cj/protocol/ExportControlled.java", "lines": [319, 319], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "com.mysql/mysql-connector-j@9.7.0", "file": "com/mysql/cj/protocol/Security.java", "lines": [90, 90], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "com.mysql/mysql-connector-j@9.7.0", "file": "com/mysql/cj/sasl/ScramSha1SaslClient.java", "lines": [81, 81], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "com.mysql/mysql-connector-j@9.7.0", "file": "com/mysql/cj/sasl/ScramSha1SaslClient.java", "lines": [103, 103], "algorithm": "SHA-1", "what": "mac", "verdict": "unreachable"},
{"component": "com.datastax.cassandra/cassandra-driver-core@3.10.2", "file": "com/datastax/driver/core/utils/UUIDs.java", "lines": [124, 124], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "com.datastax.cassandra/cassandra-driver-core@3.10.2", "file": "com/datastax/driver/core/PagingState.java", "lines": [88, 88], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "com.datastax.cassandra/cassandra-driver-core@3.10.2", "file": "com/datastax/driver/core/Token.java", "lines": [566, 566], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.mongodb/mongodb-driver-core@5.8.1", "file": "com/mongodb/internal/connection/ScramShaAuthenticator.java", "lines": [255, 255], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "org.mongodb/mongodb-driver-core@5.8.1", "file": "com/mongodb/internal/HexUtils.java", "lines": [54, 54], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "org.redisson/redisson@3.22.0", "file": "org/redisson/connection/ServiceManager.java", "lines": [371, 371], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "org.redisson/redisson@3.22.0", "file": "org/redisson/RedissonPriorityQueue.java", "lines": [128, 128], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.redisson/redisson@3.22.0", "file": "org/redisson/RedissonSortedSet.java", "lines": [138, 138], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "software.amazon.awssdk/sqs@2.31.68", "file": "software/amazon/awssdk/services/sqs/internal/MessageMD5ChecksumInterceptor.java", "lines": [243, 243], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "software.amazon.awssdk/utils@2.51.2", "file": "software/amazon/awssdk/utils/Md5Utils.java", "lines": [47, 47], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "software.amazon.awssdk/utils@2.51.2", "file": "software/amazon/awssdk/utils/Md5Utils.java", "lines": [80, 80], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "org.xerial/sqlite-jdbc@3.53.2.1", "file": "org/sqlite/SQLiteJDBCLoader.java", "lines": [139, 139], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.springframework.boot/spring-boot@4.1.1", "file": "org/springframework/boot/system/ApplicationTemp.java", "lines": [204, 204], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.springframework.boot/spring-boot@4.1.1", "file": "org/springframework/boot/ssl/pem/PemPrivateKeyParser.java", "lines": [255, 264], "algorithm": "unknown", "what": "key", "verdict": "unreachable"},
{"component": "org.springframework/spring-webflux@7.0.9", "file": "org/springframework/web/reactive/resource/ContentVersionStrategy.java", "lines": [52, 52], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.springframework/spring-webmvc@7.0.9", "file": "org/springframework/web/servlet/resource/ContentVersionStrategy.java", "lines": [45, 45], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.springframework/spring-web@7.0.9", "file": "org/springframework/web/filter/ShallowEtagHeaderFilter.java", "lines": [178, 178], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.springframework.data/spring-data-redis@4.1.1", "file": "org/springframework/data/redis/core/script/DefaultRedisScript.java", "lines": [90, 90], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "redis.clients/jedis@7.4.1", "file": "redis/clients/jedis/util/Hashing.java", "lines": [24, 24], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.pdfbox/pdfbox@3.0.5", "file": "org/apache/pdfbox/pdmodel/encryption/MessageDigests.java", "lines": [39, 39], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.pdfbox/pdfbox@3.0.5", "file": "org/apache/pdfbox/pdmodel/encryption/MessageDigests.java", "lines": [55, 55], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.tomcat.embed/tomcat-embed-core@11.0.25", "file": "org/apache/tomcat/util/net/AbstractEndpoint.java", "lines": [677, 677], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.tomcat.embed/tomcat-embed-core@11.0.25", "file": "org/apache/tomcat/util/net/jsse/PEMFile.java", "lines": [591, 591], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.logging.log4j/log4j-core@2.25.5", "file": "org/apache/logging/log4j/core/util/NameUtil.java", "lines": [59, 59], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.httpcomponents.client5/httpclient5@5.6.4", "file": "org/apache/hc/client5/http/impl/auth/NTLMEngineImpl.java", "lines": [1828, 1828], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.httpcomponents/httpclient@4.5.14", "file": "org/apache/http/impl/auth/NTLMEngineImpl.java", "lines": [1848, 1848], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "io.netty/netty-codec-http@4.2.17.Final", "file": "io/netty/handler/codec/http/websocketx/WebSocketUtil.java", "lines": [37, 37], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "io.netty/netty-codec-http@4.2.17.Final", "file": "io/netty/handler/codec/http/websocketx/WebSocketUtil.java", "lines": [52, 52], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "io.netty/netty-handler@4.2.17.Final", "file": "io/netty/handler/ssl/SslContext.java", "lines": [1296, 1296], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "io.netty/netty-handler@4.2.17.Final", "file": "io/netty/handler/ssl/SslContext.java", "lines": [1299, 1299], "algorithm": "DSA", "what": "key", "verdict": "unreachable"},
{"component": "io.netty/netty-handler@4.2.17.Final", "file": "io/netty/handler/ssl/SslContext.java", "lines": [1302, 1302], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "io.grpc/grpc-util@1.83.1", "file": "io/grpc/util/CertificateUtils.java", "lines": [85, 85], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "io.grpc/grpc-util@1.83.1", "file": "io/grpc/util/CertificateUtils.java", "lines": [88, 88], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "org.apache.kafka/kafka-clients@4.2.1", "file": "org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java", "lines": [82, 82], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "org.apache.kafka/kafka-clients@4.2.1", "file": "org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java", "lines": [88, 90], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "com.rabbitmq/amqp-client@5.38.0", "file": "com/rabbitmq/client/PemReader.java", "lines": [205, 205], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "com.rabbitmq/amqp-client@5.38.0", "file": "com/rabbitmq/client/PemReader.java", "lines": [212, 212], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "com.rabbitmq/amqp-client@5.38.0", "file": "com/rabbitmq/client/PemReader.java", "lines": [219, 219], "algorithm": "DSA", "what": "key", "verdict": "unreachable"},
{"component": "io.nats/jnats@2.27.0", "file": "io/nats/client/support/WebSocket.java", "lines": [133, 133], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.springframework.security/spring-security-crypto@7.1.1", "file": "org/springframework/security/crypto/encrypt/RsaKeyHelper.java", "lines": [156, 156], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "org.springframework.security/spring-security-crypto@7.1.1", "file": "org/springframework/security/crypto/encrypt/RsaKeyHelper.java", "lines": [93, 93], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "org.springframework.security/spring-security-core@7.1.1", "file": "org/springframework/security/converter/RsaKeyConverters.java", "lines": [154, 154], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "com.google.oauth-client/google-oauth-client@1.35.0", "file": "com/google/api/client/auth/oauth/OAuthHmacSigner.java", "lines": [60, 60], "algorithm": "SHA-1", "what": "mac", "verdict": "unreachable"}
]}
```