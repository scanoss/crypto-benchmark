I only partly answered this. I checked a handful of uses, not every one, and I could not do a full call-path analysis.

- **Inventory:** the crypto inventory tool returned no findings.
- **Method:** I grepped the dependency sources for JCA calls that name RSA, DSA, EC, MD5 or SHA-1. There are 155 dependency directories.
- **Why the verdicts are partial:** the entry point is a Spring Boot app that component-scans `com.netflix.conductor`, `io.orkes.conductor`, `dev.agentspan` and `org.conductoross.conductor`. Which beans load depends on configuration, so I could not trace every path.
- **What I classified:** I only gave a verdict where I read the call chain. The grep hits I didn't read are not in the claims, so the lists below are not exhaustive.

**Reachable**
- **`spring-boot` `ApplicationTemp.generateHash` (SHA-1, line 204):** `SessionStoreDirectory` calls `new ApplicationTemp().getDir("servlet-sessions")` when the embedded Tomcat starts. The application starts that server through `SpringApplication.run`.
- **`postgresql` `MD5Digest.encode` (MD5, line 33):** `ConnectionFactoryImpl` calls it when the server asks for MD5 authentication. The server module depends on the Postgres persistence module and the driver. The call only runs if Postgres is configured and requests MD5, so this verdict is weaker than the first.

**Unreachable**
- **`log4j-core` `NameUtil.md5` (MD5, line 59):** the only caller of `NameUtil` I found is `AbstractConfiguration`, and it calls `NameUtil.getSubName`, not `md5`.
- **`tomcat-embed-core` `AbstractEndpoint.generateCertificateDebug` (SHA-1, line 677):** this is certificate debug output for TLS. I did not trace whether the app turns that logging on, so "unreachable" is my judgment from the code, not a confirmed result.

**Other uses the grep found but I did not classify:**
- RSA, EC and DSA key parsing in `grpc-util`, `netty-handler` `SslContext`, `rabbitmq` `PemReader`, `google-auth` and `oauth-client`.
- Signatures in `google-http-client` and the Kafka OAuth assertion code.
- MD5 and SHA-1 digests in the AWS SDK, `mysql-connector-j`, `redisson`, `jedis`, `pdfbox`, `netty` `WebSocketUtil`, the Cassandra driver, `httpclient` NTLM and `nats`.
- The Conscrypt provider registrations.

```json
{"claims": [
{"component": "org.springframework.boot/spring-boot@4.1.1", "file": "org/springframework/boot/system/ApplicationTemp.java", "lines": [204, 204], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "org.postgresql/postgresql@42.7.13", "file": "org/postgresql/util/MD5Digest.java", "lines": [33, 33], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "org.apache.logging.log4j/log4j-core@2.25.5", "file": "org/apache/logging/log4j/core/util/NameUtil.java", "lines": [59, 59], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "org.apache.tomcat.embed/tomcat-embed-core@11.0.25", "file": "org/apache/tomcat/util/net/AbstractEndpoint.java", "lines": [677, 677], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```