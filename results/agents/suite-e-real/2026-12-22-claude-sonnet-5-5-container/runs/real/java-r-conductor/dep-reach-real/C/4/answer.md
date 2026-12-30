I only partly answered this. I checked the MD5 and SHA-1 digest calls in the dependencies, and only some of them. I did not trace the RSA, DSA and EC key and signature calls.

The inventory tool returned no findings, so I searched the dependency sources directly. Each call path was judged by reading code and checking which modules `app/server/build.gradle` pulls in. I did not build a call graph, so the verdicts are judgments. I did not check the Google auth and HTTP libraries, the Spring Security RSA helpers, Netty's `SslContext` key parsing, gRPC's `CertificateUtils`, or MySQL's RSA/SHA256withRSA code. I also did not check Azure's MD5, AWS's MD5, NTLM MD5 or the log4j MD5, so they have no claims below.

**Reachable**
- **`spring-boot` `ApplicationTemp.java:204`:** SHA-1 hashes the application's temp-directory path at startup.
- **`redisson` `ServiceManager.java:371`:** SHA-1 of Lua scripts. The `redis-lock` module uses Redisson.
- **`mysql-connector-j` `Security.java:90`:** SHA-1 in the `scramble411` password scramble. The app includes `mysql-persistence`.
- **`postgresql` `MD5Digest.java:33`:** MD5 for password authentication. The call path exists but only runs if the server asks for MD5 authentication.
- **`cassandra-driver-core` `UUIDs.java:124`:** MD5. The app's `IDGenerator` and `CassandraRateLimitingDAO` use `UUIDs`.
- **`cassandra-driver-core` `Token.java:566`:** MD5 for the random partitioner.
- **`cassandra-driver-core` `PagingState.java:88`:** MD5. I did not check the app for a caller, so this is the least certain one.
- **`sqlite-jdbc` `SQLiteJDBCLoader.java:139`:** MD5 when extracting the native library. The app includes `sqlite-persistence`.
- **`tomcat-embed-core` `AbstractEndpoint.java:677`:** SHA-1 certificate fingerprint. The path exists in the code but only runs if TLS is configured.
- **`pdfbox` `MessageDigests.java:39` (MD5) and `:55` (SHA-1):** The `ai` module calls `Loader.loadPDF` in `PageText.java`. These calls only run when a PDF is encrypted.

**Unreachable**
- **`redisson` `RedissonPriorityQueue.java:128` and `RedissonSortedSet.java:138`:** SHA-1. The app doesn't use these classes.
- **`jedis` `Hashing.java:24`:** MD5 for sharded hashing. The app doesn't use it.
- **`postgresql` `PasswordUtil.java:121`:** MD5. It is a deprecated helper, and the driver's connection path doesn't call it.

```json
{"claims": [
{"component": "org.springframework.boot/spring-boot@4.1.1", "file": "org/springframework/boot/system/ApplicationTemp.java", "lines": [204, 204], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "org.redisson/redisson@3.22.0", "file": "org/redisson/connection/ServiceManager.java", "lines": [371, 371], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "com.mysql/mysql-connector-j@9.7.0", "file": "com/mysql/cj/protocol/Security.java", "lines": [90, 90], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "org.postgresql/postgresql@42.7.13", "file": "org/postgresql/util/MD5Digest.java", "lines": [33, 33], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "com.datastax.cassandra/cassandra-driver-core@3.10.2", "file": "com/datastax/driver/core/utils/UUIDs.java", "lines": [124, 124], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "com.datastax.cassandra/cassandra-driver-core@3.10.2", "file": "com/datastax/driver/core/Token.java", "lines": [566, 566], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "com.datastax.cassandra/cassandra-driver-core@3.10.2", "file": "com/datastax/driver/core/PagingState.java", "lines": [88, 88], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "org.xerial/sqlite-jdbc@3.53.2.1", "file": "org/sqlite/SQLiteJDBCLoader.java", "lines": [139, 139], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "org.apache.tomcat.embed/tomcat-embed-core@11.0.25", "file": "org/apache/tomcat/util/net/AbstractEndpoint.java", "lines": [677, 677], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "org.apache.pdfbox/pdfbox@3.0.5", "file": "org/apache/pdfbox/pdmodel/encryption/MessageDigests.java", "lines": [39, 39], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "org.apache.pdfbox/pdfbox@3.0.5", "file": "org/apache/pdfbox/pdmodel/encryption/MessageDigests.java", "lines": [55, 55], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "org.redisson/redisson@3.22.0", "file": "org/redisson/RedissonPriorityQueue.java", "lines": [128, 128], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.redisson/redisson@3.22.0", "file": "org/redisson/RedissonSortedSet.java", "lines": [138, 138], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "redis.clients/jedis@7.4.1", "file": "redis/clients/jedis/util/Hashing.java", "lines": [24, 24], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.postgresql/postgresql@42.7.13", "file": "org/postgresql/util/PasswordUtil.java", "lines": [121, 121], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"}
]}
```