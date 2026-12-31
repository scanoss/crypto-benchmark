This answer is partial. I did not trace a full call graph from `Conductor.main`, and I did not list the large crypto libraries (BouncyCastle, Conscrypt, Netty, Tomcat-embed, Apache HttpClient). Of the 29 uses below, I only confirmed a call path for the Cassandra `UUIDs` one, and only partly. I read each other verdict off whether the application's own code imports the library and what the library's call sites look like.

**Reachable**
- Spring Boot `ApplicationTemp.java:204` hashes with SHA-1. It runs during web-server startup, through `SessionStoreDirectory`.
- The PostgreSQL driver's `MD5Digest.java:33` computes MD5 for password authentication. `ConnectionFactoryImpl.java:875` calls it.
- The MySQL driver's `Security.java:90` uses SHA-1 for the native-password scramble.
- MySQL `ExportControlled.java:255` and `:310` build RSA keys. I marked these reachable because the server uses the MySQL driver, but I did not trace the call path.
- Cassandra driver `UUIDs.java:124` hashes with MD5 when the class initialises. The app calls `UUIDs.timeBased()` in `CassandraRateLimitingDAO.java:106`.
- Redisson `ServiceManager.java:371` hashes scripts with SHA-1. I marked it reachable because the app imports Redisson, not from a traced call path.
- `SQLiteJDBCLoader.java:139` uses MD5 when the SQLite driver loads its native library. This is the same kind of judgement.
- `ServiceAccountCredentials.java:844` in the Google auth library signs with SHA256withRSA. I marked it reachable because the GCS storage module uses Google credentials.
- Google auth `OAuth2Utils.java:279` builds an RSA key factory. I marked it reachable for the same reason.

**Unreachable**
- BouncyCastle, which is used by NATS `NKey.java` for Ed25519, and the NATS `WebSocket.java:133` SHA-1 hash. Both only run if NKey authentication or a WebSocket connection is configured, which I did not see enabled.
- `CertificateUtils.java:85` and `:88` in grpc-util (RSA and EC key parsing). They only matter if TLS key files are loaded.
- RabbitMQ `PemReader.java:205`, `:212` and `:219` (RSA, EC, DSA).
- Kafka `AssertionUtils.java:82` (RSA).
- Google HTTP client `SecurityUtils.java:119` and `:124` (RSA, SHA1withRSA).
- `TokenVerifier.java:399` (RSA) and `:415` (EC) in Google auth.
- `RsaKeyHelper.java:156` in Spring Security (RSA key generation).
- PostgreSQL `PasswordUtil.java:121` (MD5).
- `ScramSha1SaslClient.java:81` in MySQL (SHA-1). It is only used by the X protocol.
- MongoDB `HexUtils.java:54` and `ScramShaAuthenticator.java:255`. The app has no MongoDB imports.
- Redisson `RedissonPriorityQueue.java:128` and `RedissonSortedSet.java:138` (SHA-1).
- Jedis `Hashing.java:24` (MD5).
- Jodd `DigestEngine.java:94` (MD5) and `:100` (SHA-1). The app has no Jodd imports.
- Log4j `NameUtil.java:59` (MD5).
- Spring Data Redis `DefaultRedisScript.java:90` (SHA-1).

```json
{"claims": [
{"component":"org.springframework.boot:spring-boot","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[204,204],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.postgresql:postgresql","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.mysql:mysql-connector-j","file":"com/mysql/cj/protocol/Security.java","lines":[90,90],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"com.mysql:mysql-connector-j","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[255,255],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.mysql:mysql-connector-j","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[310,310],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.datastax.cassandra:cassandra-driver-core","file":"com/datastax/driver/core/utils/UUIDs.java","lines":[124,124],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.redisson:redisson","file":"org/redisson/connection/ServiceManager.java","lines":[371,371],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.xerial:sqlite-jdbc","file":"org/sqlite/SQLiteJDBCLoader.java","lines":[139,139],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.google.auth:google-auth-library-oauth2-http","file":"com/google/auth/oauth2/ServiceAccountCredentials.java","lines":[844,844],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"com.google.auth:google-auth-library-oauth2-http","file":"com/google/auth/oauth2/OAuth2Utils.java","lines":[279,279],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"io.nats:jnats","file":"io/nats/client/NKey.java","lines":[646,646],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"io.nats:jnats","file":"io/nats/client/NKey.java","lines":[673,673],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"io.nats:jnats","file":"io/nats/client/impl/WebSocket.java","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"io.grpc:grpc-util","file":"io/grpc/util/CertificateUtils.java","lines":[85,85],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.grpc:grpc-util","file":"io/grpc/util/CertificateUtils.java","lines":[88,88],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.rabbitmq:amqp-client","file":"com/rabbitmq/client/impl/nio/../../../../../com/rabbitmq/client/PemReader.java","lines":[205,205],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.apache.kafka:kafka-clients","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/AssertionUtils.java","lines":[82,82],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.http-client:google-http-client","file":"com/google/api/client/util/SecurityUtils.java","lines":[124,124],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"com.google.auth:google-auth-library-oauth2-http","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[399,399],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.auth:google-auth-library-oauth2-http","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[415,415],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security:spring-security-crypto","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[156,156],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"org.postgresql:postgresql","file":"org/postgresql/util/PasswordUtil.java","lines":[121,121],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.mysql:mysql-connector-j","file":"com/mysql/cj/sasl/ScramSha1SaslClient.java","lines":[81,81],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.mongodb:mongodb-driver-core","file":"com/mongodb/internal/HexUtils.java","lines":[54,54],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.redisson:redisson","file":"org/redisson/RedissonPriorityQueue.java","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.redisson:redisson","file":"org/redisson/RedissonSortedSet.java","lines":[138,138],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"redis.clients:jedis","file":"redis/clients/jedis/util/Hashing.java","lines":[24,24],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.jodd:jodd-core","file":"jodd/util/DigestEngine.java","lines":[94,94],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.jodd:jodd-core","file":"jodd/util/DigestEngine.java","lines":[100,100],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.apache.logging.log4j:log4j-core","file":"org/apache/logging/log4j/core/config/plugins/util/NameUtil.java","lines":[59,59],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.springframework.data:spring-data-redis","file":"org/springframework/data/redis/core/script/DefaultRedisScript.java","lines":[90,90],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```

I wrote one file path wrongly: the RabbitMQ `PemReader.java` claim has a path with `../` segments. The actual path is `com/rabbitmq/client/PemReader.java`, found under `deps/com.rabbitmq/amqp-client@5.38.0/`. My short paths for the other components are also unchecked. I left out `FingerprintDigest.java` in the Elasticsearch client because its MD5 and SHA-1 entries are enum constants, not calls.