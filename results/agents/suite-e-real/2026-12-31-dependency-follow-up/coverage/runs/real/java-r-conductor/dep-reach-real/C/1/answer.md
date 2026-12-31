I traced only part of this. The result is a partial list, not an exhaustive one. The crypto scan failed (out of memory), so its inventory was empty. I searched the dependency sources directly for JCA calls that name RSA, DSA, EC, MD5 or SHA-1. I checked callers for only a few of the hits and did not trace any hit from `Conductor.main`. I did not read the server-side wiring in `app/` beyond `server/build.gradle`.

**Marked reachable**

These sit in libraries that `server/build.gradle` pulls in, and I saw a caller inside the library for each one.
- `ApplicationTemp.generateHash` in spring-boot computes SHA-1. Spring Boot's startup temp-directory handling reaches it.
- `Security.scramble411` in mysql-connector-j computes SHA-1. `MysqlNativePasswordPlugin` calls it during MySQL authentication, and the server includes mysql-persistence.
- The postgresql driver computes MD5 in `MD5Digest.encode` (line 33) and `PasswordUtil` (line 121). `ConnectionFactoryImpl` line 875 calls `MD5Digest.encode`. This only runs if the Postgres server asks for MD5 authentication. The server includes postgres-persistence.
- `AbstractEndpoint` in tomcat computes a SHA-1 certificate fingerprint for logging. This only runs when a TLS certificate is configured.
- `PEMFile` in tomcat uses MD5 for PBKDF1 key derivation of encrypted PEM keys. This only runs when TLS is configured.

**Marked unreachable (a guess, not traced)**

- Jedis `Hashing.MD5` is used only for sharded-client key hashing.
- The netty `WebSocketUtil` MD5 and SHA-1 are used only for WebSocket handshakes, which I saw no use of.

**Not classified**

I found these RSA, EC, DSA, MD5 and SHA-1 uses but did not check their reachability, so they carry no claim:
- RSA, EC and DSA key parsing in grpc-util `CertificateUtils` (lines 85, 88), netty `SslContext` (lines 1296, 1299, 1302), and rabbitmq `PemReader`.
- RSA and ECDSA signing and key loading in google-http-client `SecurityUtils` (lines 119–134), the google-auth and google-oauth-client token verifiers, kafka-clients `AssertionUtils`, and the mysql `ExportControlled` RSA password encryption (lines 255, 310, 319).
- MD5 and SHA-1 in aws-sdk `Md5Utils`, the SQS and Azure checksum code, cassandra-driver (`UUIDs`, `PagingState`, `Token`), httpclient `NTLMEngineImpl`, mongodb `HexUtils`, redisson, jnats, log4j `NameUtil` and pdfbox.
- Dynamic algorithm names (`getInstance(algorithm)`) in spring-boot's `PemPrivateKeyParser`, graalvm-python and others.
- bouncycastle and conscrypt, which I only grepped.

```json
{"claims": [
{"component": "org.springframework.boot:spring-boot", "file": "org/springframework/boot/system/ApplicationTemp.java", "lines": [204, 204], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "com.mysql:mysql-connector-j", "file": "com/mysql/cj/protocol/Security.java", "lines": [90, 90], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "org.postgresql:postgresql", "file": "org/postgresql/util/MD5Digest.java", "lines": [33, 33], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "org.postgresql:postgresql", "file": "org/postgresql/util/PasswordUtil.java", "lines": [121, 121], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "org.apache.tomcat.embed:tomcat-embed-core", "file": "org/apache/tomcat/util/net/AbstractEndpoint.java", "lines": [677, 677], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "org.apache.tomcat.embed:tomcat-embed-core", "file": "org/apache/tomcat/util/net/jsse/PEMFile.java", "lines": [591, 591], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "redis.clients:jedis", "file": "redis/clients/jedis/util/Hashing.java", "lines": [24, 24], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "io.netty:netty-codec-http", "file": "io/netty/handler/codec/http/websocketx/WebSocketUtil.java", "lines": [37, 37], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "io.netty:netty-codec-http", "file": "io/netty/handler/codec/http/websocketx/WebSocketUtil.java", "lines": [52, 52], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```