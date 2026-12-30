Only one use in the dependencies is reachable from the entry point. The scanner marks 56 of the 96 findings unreachable and leaves 40 unknown. I settled the unknown ones from the application source and from my recollection of Tomcat's startup code, not from a traced call graph.

**Application entry point.** `Main` starts Spring Boot with embedded Tomcat over plain HTTP, with no TLS or SSL bundle configured. `HealthController` returns "ok" and does no cryptography. `FingerprintController` has no `@RestController` or `@GetMapping`. The only path to `libb` `Digests` (SHA-256) goes through it, so Spring never routes to it and `Digests` is unreachable.

**Reachable.** `SessionIdGeneratorBase` in Tomcat uses `SecureRandom`. As I recall Tomcat's code, the session manager initialises this generator when the context starts. I did not confirm that in the dependency source. These are findings 19–22.

**Unreachable.**
- **TLS, OpenSSL, certificate and PEM code:** Tomcat's `SSLUtilBase`, `JSSE*`, `PEMFile`, the OpenSSL classes, `SSLValve`, `AjpProcessor`, and the `JNDIRealm` TLS settings. The connector is plain HTTP, so none of this runs.
- **Spring Boot:** the `ssl/pem` classes, `SslManagerBundle`, `CertificateMatcher` and `SslConnectorCustomizer`.
- **Logback:** the socket and SSL appenders, `SecureRandomFactoryBean`, and `MD5Util`.
- **Tomcat websocket client:** `DigestAuthenticator`, `Util` and `WsWebSocketContainer`.
- **Other digest and key-derivation code:** `ConcurrentMessageDigest` (MD5, SHA-1, SHA-256), `AbstractResource` SHA-256, `SecretKeyCredentialHandler` PBKDF2, `ApplicationTemp` SHA-1, and spring-core `DigestUtils` and `AlternativeJdkIdGenerator`. I could not trace these to a request path, so this is my judgement. `ConcurrentMessageDigest` and `AbstractResource` are the least certain.

```json
{"claims": [
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/util/SessionIdGeneratorBase.java","lines":[233,233],"algorithm":"unknown","what":"other","verdict":"reachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/util/SessionIdGeneratorBase.java","lines":[261,261],"algorithm":"unknown","what":"other","verdict":"reachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/util/SessionIdGeneratorBase.java","lines":[263,263],"algorithm":"unknown","what":"other","verdict":"reachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/util/SessionIdGeneratorBase.java","lines":[279,279],"algorithm":"unknown","what":"other","verdict":"reachable"},
{"component":"pkg:maven/org.cbench.handlerspring/libb@1.0.0","file":"org/cbench/handlerspring/libb/Digests.java","lines":[11,11],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/security/ConcurrentMessageDigest.java","lines":[134,134],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/security/ConcurrentMessageDigest.java","lines":[172,172],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/webresources/AbstractResource.java","lines":[148,148],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[674,674],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[679,679],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[593,593],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[407,407],"algorithm":"AES","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[566,566],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[329,329],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/JSSESSLContext.java","lines":[45,45],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/SSLUtilBase.java","lines":[562,562],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/realm/SecretKeyCredentialHandler.java","lines":[73,73],"algorithm":"PBKDF2","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/realm/JNDIRealm.java","lines":[2764,2764],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/panama/OpenSSLLibrary.java","lines":[243,243],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/DigestAuthenticator.java","lines":[158,158],"algorithm":"unknown","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/WsWebSocketContainer.java","lines":[979,979],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/util/MD5Util.java","lines":[29,29],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SSLContextFactoryBean.java","lines":[80,80],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot-autoconfigure@4.1.2","file":"org/springframework/boot/autoconfigure/ssl/CertificateMatcher.java","lines":[54,54],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/SslManagerBundle.java","lines":[73,73],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemCertificateParser.java","lines":[77,77],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[244,244],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[192,192],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework/spring-core@7.0.10","file":"org/springframework/util/DigestUtils.java","lines":[115,115],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework/spring-core@7.0.10","file":"org/springframework/util/AlternativeJdkIdGenerator.java","lines":[42,42],"algorithm":"unknown","what":"other","verdict":"unreachable"}
]}
```