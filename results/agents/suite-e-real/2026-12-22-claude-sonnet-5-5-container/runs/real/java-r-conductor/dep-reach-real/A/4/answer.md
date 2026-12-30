I traced 40 uses of RSA, ECDSA, MD5 and SHA-1 in the dependencies. 18 are reachable from `Conductor.main`, and 22 are not. I didn't find any DSA, ECDH, Ed25519 or X25519 use in the dependencies' source, apart from DSA and EC key parsing in unreachable TLS helpers. Neither the BouncyCastle nor the Conscrypt jar is on any path from `main`, so I left them out.

I didn't build a call graph. I grepped each dependency for the algorithm calls, then checked who calls each one and whether a module the server wires in reaches it. The `app/server/build.gradle` file shows which modules the server wires in. Some verdicts rest on judgment, and the main assumptions are below.

**Reachable**
- **Spring Boot:** `ApplicationTemp` computes SHA-1 when Tomcat sets up its session directory.
- **Redisson:** `ServiceManager.calcSHA` computes SHA-1. The redis-lock module calls `getLock`, which evaluates a script and so calls it.
- **Postgres driver:** `MD5Digest.encode` is used for MD5 password authentication.
- **MySQL driver:** `Security.java` computes SHA-1 for native-password authentication. `ExportControlled` does RSA key parsing and an RSA signature for `caching_sha2` authentication.
- **Cassandra driver:**
  - `PagingState` and `Token` use MD5.
  - `UUIDs` uses MD5 in the node-id hash behind `UUIDs.timeBased()`, which the app calls.
- **MongoDB driver:** `HexUtils` computes MD5. I assumed the ai module's MongoDB client reaches it.
- **AWS SDK:** `Md5Utils` and the SQS checksum interceptor use MD5.
- **Azure storage:** `UploadUtils` computes MD5 in the blob upload path.
- **Google HTTP client:** the RSA key factory and the SHA256withRSA signer are used for service-account signing. I assumed the GCS storage module goes through them.

**Unreachable**
- Things the app never calls:
  - PDFBox encryption. The app only builds unencrypted PDFs.
  - sqlite-jdbc `md5sum`. Its only caller is commented out.
  - log4j `NameUtil.md5`.
  - Redisson's `RedissonPriorityQueue` and `RedissonSortedSet`.
  - Spring MVC `ContentVersionStrategy`, `ShallowEtagHeaderFilter` and spring-data-redis `DefaultRedisScript`.
  - Jedis `Hashing`.
  - Netty and NATS WebSocket handshakes.
  - OAuth, OpenID and token verifiers.
  - OAuth RSA signing and the ECDSA signer.
  - Kafka OAuth assertions.
  - RabbitMQ `PemReader`.
  - Spring Security RSA helpers.
  - Postgres `PasswordUtil`.
  - NTLM.
- Things that only run if TLS or PEM keys are configured, which the server doesn't do by default:
  - Tomcat certificate and PEM handling.
  - Netty `SslContext` key parsing.
  - gRPC `CertificateUtils`.

I rated those as unreachable, but a static call graph would probably count the Tomcat ones as reachable. I did not list `DigestUtils` in Spring core or the Guava `Hashing` definitions as claims.

```json
{"claims": [
{"component": "org.springframework.boot:spring-boot", "file": "org/springframework/boot/system/ApplicationTemp.java", "lines": [204, 204], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "org.redisson:redisson", "file": "org/redisson/connection/ServiceManager.java", "lines": [371, 371], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "org.redisson:redisson", "file": "org/redisson/RedissonPriorityQueue.java", "lines": [128, 128], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.redisson:redisson", "file": "org/redisson/RedissonSortedSet.java", "lines": [138, 138], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.postgresql:postgresql", "file": "org/postgresql/util/MD5Digest.java", "lines": [33, 33], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "org.postgresql:postgresql", "file": "org/postgresql/util/PasswordUtil.java", "lines": [121, 121], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "com.mysql:mysql-connector-j", "file": "com/mysql/cj/protocol/Security.java", "lines": [90, 90], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "com.mysql:mysql-connector-j", "file": "com/mysql/cj/protocol/ExportControlled.java", "lines": [255, 255], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "com.mysql:mysql-connector-j", "file": "com/mysql/cj/protocol/ExportControlled.java", "lines": [310, 310], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "com.mysql:mysql-connector-j", "file": "com/mysql/cj/protocol/ExportControlled.java", "lines": [319, 319], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "com.datastax.cassandra:cassandra-driver-core", "file": "com/datastax/driver/core/PagingState.java", "lines": [88, 88], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "com.datastax.cassandra:cassandra-driver-core", "file": "com/datastax/driver/core/Token.java", "lines": [566, 566], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "com.datastax.cassandra:cassandra-driver-core", "file": "com/datastax/driver/core/utils/UUIDs.java", "lines": [124, 124], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "org.mongodb:mongodb-driver-core", "file": "com/mongodb/internal/HexUtils.java", "lines": [54, 54], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "software.amazon.awssdk:utils", "file": "software/amazon/awssdk/utils/Md5Utils.java", "lines": [47, 47], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "software.amazon.awssdk:utils", "file": "software/amazon/awssdk/utils/Md5Utils.java", "lines": [80, 80], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "software.amazon.awssdk:sqs", "file": "software/amazon/awssdk/services/sqs/internal/MessageMD5ChecksumInterceptor.java", "lines": [243, 243], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "com.azure:azure-storage-common", "file": "com/azure/storage/common/implementation/UploadUtils.java", "lines": [165, 165], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "com.google.http-client:google-http-client", "file": "com/google/api/client/util/SecurityUtils.java", "lines": [119, 119], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "com.google.http-client:google-http-client", "file": "com/google/api/client/util/SecurityUtils.java", "lines": [129, 129], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "com.google.http-client:google-http-client", "file": "com/google/api/client/util/SecurityUtils.java", "lines": [124, 124], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "com.google.http-client:google-http-client", "file": "com/google/api/client/util/SecurityUtils.java", "lines": [134, 134], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "org.xerial:sqlite-jdbc", "file": "org/sqlite/SQLiteJDBCLoader.java", "lines": [139, 139], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.logging.log4j:log4j-core", "file": "org/apache/logging/log4j/core/util/NameUtil.java", "lines": [59, 59], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.pdfbox:pdfbox", "file": "org/apache/pdfbox/pdmodel/encryption/MessageDigests.java", "lines": [39, 39], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.pdfbox:pdfbox", "file": "org/apache/pdfbox/pdmodel/encryption/MessageDigests.java", "lines": [55, 55], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.tomcat.embed:tomcat-embed-core", "file": "org/apache/tomcat/util/net/AbstractEndpoint.java", "lines": [677, 677], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.tomcat.embed:tomcat-embed-core", "file": "org/apache/tomcat/util/net/jsse/PEMFile.java", "lines": [591, 591], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "io.netty:netty-codec-http", "file": "io/netty/handler/codec/http/websocketx/WebSocketUtil.java", "lines": [37, 37], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "io.netty:netty-codec-http", "file": "io/netty/handler/codec/http/websocketx/WebSocketUtil.java", "lines": [52, 52], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "io.netty:netty-handler", "file": "io/netty/handler/ssl/SslContext.java", "lines": [1296, 1296], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "io.nats:jnats", "file": "io/nats/client/support/WebSocket.java", "lines": [133, 133], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "redis.clients:jedis", "file": "redis/clients/jedis/util/Hashing.java", "lines": [24, 24], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.httpcomponents.client5:httpclient5", "file": "org/apache/hc/client5/http/impl/auth/NTLMEngineImpl.java", "lines": [1828, 1828], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "com.google.auth:google-auth-library-oauth2-http", "file": "com/google/auth/oauth2/TokenVerifier.java", "lines": [399, 399], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "com.google.auth:google-auth-library-oauth2-http", "file": "com/google/auth/oauth2/TokenVerifier.java", "lines": [415, 415], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "org.apache.kafka:kafka-clients", "file": "org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java", "lines": [88, 88], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "com.rabbitmq:amqp-client", "file": "com/rabbitmq/client/PemReader.java", "lines": [205, 205], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "org.springframework.security:spring-security-crypto", "file": "org/springframework/security/crypto/encrypt/RsaKeyHelper.java", "lines": [156, 156], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "io.grpc:grpc-util", "file": "io/grpc/util/CertificateUtils.java", "lines": [85, 85], "algorithm": "RSA", "what": "key", "verdict": "unreachable"}
]}
```