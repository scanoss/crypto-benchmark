Of the 96 inventory findings, one is reachable from the entry point. It is the SHA-256 digest in `libb`. The call chain is `liba` `Fingerprint.of`, then `libb` `Digests.digest`, then `MessageDigest.getInstance`.

I list 18 findings as unreachable. The scanner marked 40 findings "unknown", meaning it found no call path either way. I haven't seen a path for any of them, so I left them out of the claims. Most are in Tomcat: SHA-256, SHA-1 and MD5 digests in `AbstractResource`, `AbstractEndpoint` and `ConcurrentMessageDigest`, plus SecureRandom use in `SessionIdGeneratorBase` and `OpenSSLLibrary`.

I did not itemize the other findings, mostly certificate and protocol entries, plus a few with no algorithm named. I only fetched the hash, cipher, KDF, signature and random-generator findings, and I did not check any call path or source file myself. The verdicts are the scanner's.

I couldn't run shell commands, so I used the inventory search tool.

```json
{"claims": [
{"component": "pkg:maven/org.cbench.handlerspring/libb@1.0.0", "file": "org/cbench/handlerspring/libb/Digests.java", "lines": [11, 11], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:maven/ch.qos.logback/logback-core@1.5.38", "file": "ch/qos/logback/core/util/MD5Util.java", "lines": [29, 29], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27", "file": "org/apache/tomcat/util/net/jsse/PEMFile.java", "lines": [593, 593], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27", "file": "org/apache/tomcat/websocket/DigestAuthenticator.java", "lines": [158, 158], "algorithm": "unknown", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.boot/spring-boot@4.1.2", "file": "org/springframework/boot/system/ApplicationTemp.java", "lines": [192, 192], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework/spring-core@7.0.10", "file": "org/springframework/util/DigestUtils.java", "lines": [115, 115], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27", "file": "org/apache/tomcat/util/net/jsse/PEMFile.java", "lines": [407, 407], "algorithm": "AES", "what": "other", "verdict": "unreachable"},
{"component": "pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27", "file": "org/apache/tomcat/util/net/jsse/PEMFile.java", "lines": [527, 527], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.boot/spring-boot@4.1.2", "file": "org/springframework/boot/ssl/pem/PemPrivateKeyParser.java", "lines": [447, 447], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27", "file": "org/apache/catalina/realm/SecretKeyCredentialHandler.java", "lines": [73, 73], "algorithm": "PBKDF2", "what": "other", "verdict": "unreachable"},
{"component": "pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27", "file": "org/apache/tomcat/util/net/jsse/PEMFile.java", "lines": [615, 615], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.boot/spring-boot@4.1.2", "file": "org/springframework/boot/ssl/pem/PemPrivateKeyParser.java", "lines": [445, 445], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27", "file": "org/apache/tomcat/util/net/openssl/OpenSSLX509Certificate.java", "lines": [145, 145], "algorithm": "unknown", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27", "file": "org/apache/tomcat/util/net/openssl/panama/OpenSSLX509Certificate.java", "lines": [145, 145], "algorithm": "unknown", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework.boot/spring-boot-autoconfigure@4.1.2", "file": "org/springframework/boot/autoconfigure/ssl/CertificateMatcher.java", "lines": [54, 54], "algorithm": "unknown", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:maven/ch.qos.logback/logback-core@1.5.38", "file": "ch/qos/logback/core/net/ssl/SecureRandomFactoryBean.java", "lines": [49, 50], "algorithm": "SHA1PRNG", "what": "other", "verdict": "unreachable"},
{"component": "pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27", "file": "org/apache/tomcat/websocket/Util.java", "lines": [141, 141], "algorithm": "SHA1PRNG", "what": "other", "verdict": "unreachable"},
{"component": "pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27", "file": "org/apache/tomcat/websocket/Util.java", "lines": [150, 150], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:maven/org.springframework/spring-core@7.0.10", "file": "org/springframework/util/AlternativeJdkIdGenerator.java", "lines": [42, 42], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:maven/ch.qos.logback/logback-classic@1.5.38", "file": "ch/qos/logback/classic/net/SimpleSSLSocketServer.java", "lines": [91, 91], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:maven/ch.qos.logback/logback-classic@1.5.38", "file": "ch/qos/logback/classic/net/SimpleSocketServer.java", "lines": [100, 100], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:maven/ch.qos.logback/logback-core@1.5.38", "file": "ch/qos/logback/core/net/AbstractSSLSocketAppender.java", "lines": [61, 61], "algorithm": "unknown", "what": "protocol", "verdict": "unreachable"}
]}
```