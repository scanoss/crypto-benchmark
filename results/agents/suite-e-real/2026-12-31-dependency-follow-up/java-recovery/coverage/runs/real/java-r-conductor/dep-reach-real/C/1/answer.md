I traced 12 uses in the dependencies as reachable from `Conductor.main` and 28 as not reachable. Most of the reachable ones are judgment calls, because no tool could walk the full call graph. Spring dependency injection and the SSL, database and cloud client modules, which the app only loads when configured, hide most of the paths.

**Reachable:**
- **spring-boot, `ApplicationTemp.java:204`:** SHA-1. The embedded Tomcat session store calls it at startup.
- **cassandra-driver-core:** MD5 in `UUIDs.java:124`, run through `UUIDs.timeBased()`, which `CassandraRateLimitingDAO` calls. MD5 in `Token.java:566` is a static path only. It runs only if Cassandra reports the RandomPartitioner.
- **netty-handler, `SslContext.java:1296/1299/1302`:** RSA, DSA and EC private-key parsing. The scanner's inventory marks these reachable.
- **pdfbox:** MD5 in `MessageDigests.java:39` (the inventory marks it reachable) and SHA-1 in `MessageDigests.java:55`. The app loads PDFs with `Loader.loadPDF`, which can reach the encryption handlers.
- **google-http-client:** the RSA key factory at `SecurityUtils.java:119` and SHA256withRSA at `:129`. These sit on the `GoogleCredentials` service-account path used by the GCS and Gemini modules.
- **mysql-connector-j:** SHA-1 in `Security.java:90`, and RSA in `Sha256PasswordPlugin.java:169`, `CachingSha2PasswordPlugin.java:156` and `ExportControlled.java:255`. All are on the driver's login path.
- **postgresql, `MD5Digest.java:33`:** MD5. The login handler calls it when the server asks for MD5 authentication.
- **tomcat-embed-core, `ConcurrentMessageDigest.java:172`:** MD5 and SHA-1. They are set up in the class's static initializer, which runs when the static-resource ETag code first uses the class.
- **redisson, `ServiceManager.java:371`:** SHA-1 for Lua script hashes.
- **jnats, `WebSocket.java:133`:** SHA-1 for the WebSocket handshake. This is a static path through `SocketDataPort`.
- **awssdk sqs, `MessageMD5ChecksumInterceptor.java:243`:** MD5. The SQS client registers this interceptor by default.

**Not reachable:** I found no caller, or the app's configuration never takes that path.
- Application utilities: `NameUtil.md5` in log4j, jedis `Hashing.MD5`, the PostgreSQL `PasswordUtil` helper, and the commons-io default MD5 stream.
- Unused features:
  - Azure `UploadUtils` MD5, because the app uses `BlockBlobClient`, not `BlobAsyncClient`.
  - NTLM MD5 in httpclient 4.5.14 and httpclient5.
  - The sqlite loader's `md5sum`, whose only call in `SQLiteConnection` is commented out.
  - Mongo `HexUtils` MD5.
- No TLS or JWT configuration: grpc-util key parsing, Tomcat PEM and certificate-debug code, rabbitmq `PemReader`, kafka `AssertionUtils`, the Google token verifiers, `OAuthRsaSigner`, the `SHA1withRSA` and ECDSA helpers in `SecurityUtils`, and the python-language `CertUtils`.
- Other: the spring-security-crypto RSA helpers, the netty `WebSocketUtil` MD5 and SHA-1, the Redisson sorted-set SHA-1, and the AWS `Md5Utils` MD5.

**Not covered:**
- **bcprov-lts8on and conscrypt:** I didn't list them. They hold thousands of findings, and the scanner marks none of the BouncyCastle ones reachable.
- **Constants and wrappers:** I left out places where the algorithm is only a constant or passed through, such as commons-codec `DigestUtils`, Guava `Hashing` and the Spring password-encoder map. The app only calls `DigestUtils.sha256Hex`.
- **Version mismatch:** some inventory component versions differ from the `deps` directories. I used the source in `deps`.

```json
{"claims": [
{"component":"org.springframework.boot/spring-boot@4.1.1","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[204,204],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"com.datastax.cassandra/cassandra-driver-core@3.10.2","file":"com/datastax/driver/core/utils/UUIDs.java","lines":[124,124],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.datastax.cassandra/cassandra-driver-core@3.10.2","file":"com/datastax/driver/core/Token.java","lines":[566,566],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"io.netty/netty-handler@4.2.17.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1296,1296],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"io.netty/netty-handler@4.2.17.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1299,1299],"algorithm":"DSA","what":"key","verdict":"reachable"},
{"component":"io.netty/netty-handler@4.2.17.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1302,1302],"algorithm":"ECDSA","what":"key","verdict":"reachable"},
{"component":"org.apache.pdfbox/pdfbox@3.0.5","file":"org/apache/pdfbox/pdmodel/encryption/MessageDigests.java","lines":[39,39],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.apache.pdfbox/pdfbox@3.0.5","file":"org/apache/pdfbox/pdmodel/encryption/MessageDigests.java","lines":[55,55],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[119,119],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[129,129],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[124,124],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[134,134],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/Security.java","lines":[90,90],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/a/authentication/Sha256PasswordPlugin.java","lines":[169,169],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/a/authentication/CachingSha2PasswordPlugin.java","lines":[156,156],"algorithm":"RSA","what":"public-key-encryption","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[255,255],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[310,310],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[319,319],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"org.postgresql/postgresql@42.7.13","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.postgresql/postgresql@42.7.13","file":"org/postgresql/util/PasswordUtil.java","lines":[121,121],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.tomcat.embed/tomcat-embed-core@11.0.25","file":"org/apache/tomcat/util/security/ConcurrentMessageDigest.java","lines":[172,172],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"org.apache.tomcat.embed/tomcat-embed-core@11.0.25","file":"org/apache/tomcat/util/security/ConcurrentMessageDigest.java","lines":[172,172],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.apache.tomcat.embed/tomcat-embed-core@11.0.25","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[677,677],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.apache.tomcat.embed/tomcat-embed-core@11.0.25","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[591,591],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/connection/ServiceManager.java","lines":[371,371],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/RedissonPriorityQueue.java","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/RedissonSortedSet.java","lines":[138,138],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"io.nats/jnats@2.27.0","file":"io/nats/client/support/WebSocket.java","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"software.amazon.awssdk/sqs@2.31.68","file":"software/amazon/awssdk/services/sqs/internal/MessageMD5ChecksumInterceptor.java","lines":[243,243],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"software.amazon.awssdk/utils@2.51.2","file":"software/amazon/awssdk/utils/Md5Utils.java","lines":[47,47],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"software.amazon.awssdk/utils@2.51.2","file":"software/amazon/awssdk/utils/Md5Utils.java","lines":[80,80],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.logging.log4j/log4j-core@2.25.5","file":"org/apache/logging/log4j/core/util/NameUtil.java","lines":[59,59],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"redis.clients/jedis@7.4.1","file":"redis/clients/jedis/util/Hashing.java","lines":[24,24],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.xerial/sqlite-jdbc@3.53.2.1","file":"org/sqlite/SQLiteJDBCLoader.java","lines":[139,139],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.azure/azure-storage-common@12.24.1","file":"com/azure/storage/common/implementation/UploadUtils.java","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.mongodb/mongodb-driver-core@5.8.1","file":"com/mongodb/internal/HexUtils.java","lines":[54,54],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.httpcomponents.client5/httpclient5@5.6.4","file":"org/apache/hc/client5/http/impl/auth/NTLMEngineImpl.java","lines":[1828,1828],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.httpcomponents/httpclient@4.5.14","file":"org/apache/http/impl/auth/NTLMEngineImpl.java","lines":[1848,1848],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-codec-http@4.2.17.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[37,37],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-codec-http@4.2.17.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"io.grpc/grpc-util@1.83.1","file":"io/grpc/util/CertificateUtils.java","lines":[85,85],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.grpc/grpc-util@1.83.1","file":"io/grpc/util/CertificateUtils.java","lines":[88,88],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.rabbitmq/amqp-client@5.38.0","file":"com/rabbitmq/client/PemReader.java","lines":[205,205],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.rabbitmq/amqp-client@5.38.0","file":"com/rabbitmq/client/PemReader.java","lines":[212,212],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.rabbitmq/amqp-client@5.38.0","file":"com/rabbitmq/client/PemReader.java","lines":[219,219],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"org.apache.kafka/kafka-clients@4.2.1","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java","lines":[82,82],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.apache.kafka/kafka-clients@4.2.1","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java","lines":[88,88],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"org.apache.kafka/kafka-clients@4.2.1","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java","lines":[90,90],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[399,399],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[415,415],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.google.oauth-client/google-oauth-client@1.35.0","file":"com/google/api/client/auth/openidconnect/IdTokenVerifier.java","lines":[675,675],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.oauth-client/google-oauth-client@1.35.0","file":"com/google/api/client/auth/openidconnect/IdTokenVerifier.java","lines":[691,691],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[156,156],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[93,93],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"org.graalvm.python/python-language@25.0.5","file":"com/oracle/graal/python/builtins/objects/ssl/CertUtils.java","lines":[881,881],"algorithm":"RSA","what":"key","verdict":"unreachable"}
]}
```