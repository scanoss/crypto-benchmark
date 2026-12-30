This list is partial and only partly checked. The inventory tool returned no findings, so I found the uses by grepping the dependency sources. I then checked reachability by reading the callers, not by building a call graph from `Conductor.main`. Nothing here was run.

Only the sqlite-jdbc MD5 verdict comes from finding no caller at all. For the others, I read the callers I name below and did not trace each path back to `main`. Many other candidate uses are not claimed because I did not trace them. Those include netty, tomcat, kafka, the google libraries, the AWS SDK, nats and log4j.

**Reachable**
- **cassandra-driver `UUIDs.makeNode` (MD5, line 124):** the app calls `UUIDs.startOf` and `UUIDs.timeBased` in `CassandraRateLimitingDAO`.
- **postgresql `ConnectionFactoryImpl` (MD5, `MD5Digest`, line 33):** the driver's password-authentication code calls it at line 875.
- **mysql-connector-j `Security` (SHA-1, line 90):** `scramble411` is called by `MysqlNativePasswordPlugin` during authentication.
- **mysql-connector-j `ExportControlled` (RSA key parsing, lines 255 and 310):** `Sha256PasswordPlugin` calls `encryptWithRSAPublicKey` during authentication. I did not trace the caller of the private-key parser at line 310, so only line 255 has a caller I read.
- **spring-boot `ApplicationTemp` (SHA-1, line 204):** `SessionStoreDirectory` calls `new ApplicationTemp().getDir(...)` in the web server's session setup.
- **redisson `ServiceManager.calcSHA` (SHA-1, line 371):** the app's `RedisLock` uses Redisson, and `calcSHA` caches script hashes. I did not trace the call chain from `RedisLock`.

**Unreachable**
- **sqlite-jdbc `md5sum` (MD5, line 139):** nothing in the loader calls it.
- **redisson `RedissonPriorityQueue` and `RedissonSortedSet` (SHA-1, lines 128 and 138):** the app's only Redisson use I found is the lock in `RedisLock`. These two queue classes are not part of it.
- **jedis `Hashing.MD5` (MD5, line 24):** it is used only for sharding hashes, and nothing in jedis or the app references it.
- **postgresql `PasswordUtil.encodeMD5` (MD5, line 121):** it is a password-encoding utility. I found no caller in the driver's connection flow.

```json
{"claims": [
{"component": "com.datastax.cassandra:cassandra-driver-core@3.10.2", "file": "com/datastax/driver/core/utils/UUIDs.java", "lines": [124, 124], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "org.postgresql:postgresql@42.7.13", "file": "org/postgresql/util/MD5Digest.java", "lines": [33, 33], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "org.postgresql:postgresql@42.7.13", "file": "org/postgresql/util/PasswordUtil.java", "lines": [121, 121], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "com.mysql:mysql-connector-j@9.7.0", "file": "com/mysql/cj/protocol/Security.java", "lines": [90, 90], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "com.mysql:mysql-connector-j@9.7.0", "file": "com/mysql/cj/protocol/ExportControlled.java", "lines": [255, 255], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "org.springframework.boot:spring-boot@4.1.1", "file": "org/springframework/boot/system/ApplicationTemp.java", "lines": [204, 204], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "org.redisson:redisson@3.22.0", "file": "org/redisson/connection/ServiceManager.java", "lines": [371, 371], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "org.redisson:redisson@3.22.0", "file": "org/redisson/RedissonPriorityQueue.java", "lines": [128, 128], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "org.redisson:redisson@3.22.0", "file": "org/redisson/RedissonSortedSet.java", "lines": [138, 138], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "redis.clients:jedis@7.4.1", "file": "redis/clients/jedis/util/Hashing.java", "lines": [24, 24], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.xerial:sqlite-jdbc@3.53.2.1", "file": "org/sqlite/SQLiteJDBCLoader.java", "lines": [139, 139], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"}
]}
```