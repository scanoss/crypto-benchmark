I found 46 uses of RSA, DSA, EC, MD5 and SHA-1 in the dependencies. Of these, 10 are reachable from `Conductor.main` and 36 are not. The list probably isn't complete: it comes from searches for crypto calls by name. The reachability calls rest on spot checks of callers and on which modules the server's `build.gradle` pulls in, not a full call graph.

I left out `bcprov-lts8on` (BouncyCastle) and `conscrypt`, because I found no calls into them from the code I checked. I also skipped algorithm names that appear only as constants or enum values, and uses of SHA-256 and other algorithms outside your list.

**Reachable (10):**
- **Spring Boot `ApplicationTemp`:** it uses SHA-1 at startup, through `SessionStoreDirectory` and the web server temp directory.
- **Redisson `ServiceManager.calcSHA`:** it uses SHA-1. `redis-lock` calls `Redisson.create`.
- **MySQL `Security.scramble411`:** it uses SHA-1 for the native password. The server includes `mysql-persistence`, but I did not trace the call from the driver's authentication code.
- **MySQL `ExportControlled`:** the RSA public-key decode, used by the `sha256`/`caching_sha2` password plugins. I did not trace this call either.
- **Postgres `ConnectionFactoryImpl`:** it calls `MD5Digest.encode` for MD5 password authentication.
- **Cassandra `Token`:** the MD5 hash for the RandomPartitioner. It is only a static path, so whether it runs depends on the cluster's partitioner.
- **AWS SQS `MessageMD5ChecksumInterceptor`:** it computes MD5 checksums of messages.
- **Google `SecurityUtils` and `OAuth2Utils`:** the RSA key factory and SHA256withRSA, used for service-account credentials. The path runs through `awss3`/GCS storage. I did not trace it through the GCS client.

**Unreachable (36):** nothing on the application's path calls them.
- **Spring:** the MD5 ETag and content-version helpers, the Spring Security RSA helpers and the Spring Data Redis SHA-1 script hash.
- **Servers and wire protocols:** Tomcat (including its debug and PEM code), Netty, gRPC, NATS WebSocket, RabbitMQ PEM and Kafka OAuth.
- **Other clients:** the Mongo SCRAM and `hexMD5` code, the Jedis hashing helper, the pdfbox code, the HttpClient NTLM code and the Azure upload helper.
- **Not called from anywhere:** the Redisson sorted-set and priority-queue SHA-1, the sqlite `md5sum`, and the Postgres `PasswordUtil`.
- **Left out of the unreachable list:** the Cassandra `UUIDs` MD5, which nothing outside its own class calls. I did not claim it either way.

```json
{"claims": [
{"component":"org.springframework.boot/spring-boot@4.1.1","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[204,204],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/connection/ServiceManager.java","lines":[371,371],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/Security.java","lines":[90,90],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[255,255],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"org.postgresql/postgresql@42.7.13","file":"org/postgresql/util/MD5Digest.java","lines":[33,33],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.datastax.cassandra/cassandra-driver-core@3.10.2","file":"com/datastax/driver/core/Token.java","lines":[566,566],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"software.amazon.awssdk/sqs@2.31.68","file":"software/amazon/awssdk/services/sqs/internal/MessageMD5ChecksumInterceptor.java","lines":[243,243],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[119,119],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[129,129],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/OAuth2Utils.java","lines":[279,279],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[124,124],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"com.google.http-client/google-http-client@2.1.0","file":"com/google/api/client/util/SecurityUtils.java","lines":[134,134],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[310,310],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.mysql/mysql-connector-j@9.7.0","file":"com/mysql/cj/protocol/ExportControlled.java","lines":[319,319],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"org.postgresql/postgresql@42.7.13","file":"org/postgresql/util/PasswordUtil.java","lines":[121,121],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.datastax.cassandra/cassandra-driver-core@3.10.2","file":"com/datastax/driver/core/utils/UUIDs.java","lines":[124,124],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.datastax.cassandra/cassandra-driver-core@3.10.2","file":"com/datastax/driver/core/PagingState.java","lines":[88,88],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/RedissonPriorityQueue.java","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.redisson/redisson@3.22.0","file":"org/redisson/RedissonSortedSet.java","lines":[138,138],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.xerial/sqlite-jdbc@3.53.2.1","file":"org/sqlite/SQLiteJDBCLoader.java","lines":[139,139],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"com.azure/azure-storage-common@12.24.1","file":"com/azure/storage/common/implementation/UploadUtils.java","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"redis.clients/jedis@7.4.1","file":"redis/clients/jedis/util/Hashing.java","lines":[24,24],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.mongodb/mongodb-driver-core@5.8.1","file":"com/mongodb/internal/HexUtils.java","lines":[54,54],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.pdfbox/pdfbox@3.0.5","file":"org/apache/pdfbox/pdmodel/encryption/MessageDigests.java","lines":[39,39],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.pdfbox/pdfbox@3.0.5","file":"org/apache/pdfbox/pdmodel/encryption/MessageDigests.java","lines":[55,55],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[399,399],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.auth/google-auth-library-oauth2-http@1.42.1","file":"com/google/auth/oauth2/TokenVerifier.java","lines":[415,415],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"com.google.oauth-client/google-oauth-client@1.35.0","file":"com/google/api/client/auth/openidconnect/IdTokenVerifier.java","lines":[675,675],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.google.oauth-client/google-oauth-client@1.35.0","file":"com/google/api/client/auth/openidconnect/IdTokenVerifier.java","lines":[691,691],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"org.apache.logging.log4j/log4j-core@2.25.5","file":"org/apache/logging/log4j/core/util/NameUtil.java","lines":[59,59],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.httpcomponents.client5/httpclient5@5.6.4","file":"org/apache/hc/client5/http/impl/auth/NTLMEngineImpl.java","lines":[1828,1828],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.httpcomponents/httpclient@4.5.14","file":"org/apache/http/impl/auth/NTLMEngineImpl.java","lines":[1848,1848],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"org.apache.tomcat.embed/tomcat-embed-core@11.0.25","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[677,677],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.apache.tomcat.embed/tomcat-embed-core@11.0.25","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[591,591],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"software.amazon.awssdk/utils@2.51.2","file":"software/amazon/awssdk/utils/Md5Utils.java","lines":[47,47],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"software.amazon.awssdk/utils@2.51.2","file":"software/amazon/awssdk/utils/Md5Utils.java","lines":[80,80],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-codec-http@4.2.17.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[37,37],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-codec-http@4.2.17.Final","file":"io/netty/handler/codec/http/websocketx/WebSocketUtil.java","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.17.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1296,1296],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.17.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1299,1299],"algorithm":"DSA","what":"key","verdict":"unreachable"},
{"component":"io.netty/netty-handler@4.2.17.Final","file":"io/netty/handler/ssl/SslContext.java","lines":[1302,1302],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"io.grpc/grpc-util@1.83.1","file":"io/grpc/util/CertificateUtils.java","lines":[85,85],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.grpc/grpc-util@1.83.1","file":"io/grpc/util/CertificateUtils.java","lines":[88,88],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[156,156],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"org.springframework.security/spring-security-crypto@7.1.1","file":"org/springframework/security/crypto/encrypt/RsaKeyHelper.java","lines":[93,93],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"io.nats/jnats@2.27.0","file":"io/nats/client/support/WebSocket.java","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"org.apache.kafka/kafka-clients@4.2.1","file":"org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java","lines":[88,90],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"com.rabbitmq/amqp-client@5.38.0","file":"com/rabbitmq/client/PemReader.java","lines":[205,205],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"com.rabbitmq/amqp-client@5.38.0","file":"com/rabbitmq/client/PemReader.java","lines":[219,219],"algorithm":"DSA","what":"key","verdict":"unreachable"}
]}
```