Static analysis found no cryptography in the dependencies that the application reaches with confidence. Of 88 findings, 84 are unreachable and 4 have unknown reachability. I did not inspect the source files myself, so the algorithm and "what" labels below are inferred from the inventory's file and API names.

**Reachability unknown (4):**
- `ApplicationTemp.java:192` in spring-boot calls `MessageDigest.getInstance("SHA-1")`. I marked it reachable. Spring Boot's web server startup uses `ApplicationTemp` to build its temp directory. The scanner's call chain for it is partly spurious, though, so this is an inference.
- Tomcat `JNDIRealm.java` lines 2764, 2769 and 2804 are TLS context setup for LDAP. I marked them unreachable. The scanner's chain runs through banner printing and property conversion, which doesn't make sense, and the application has no JNDI realm.

**Unreachable (84):** The scanner found no call path from the entry point for these.
- **logback:** the TLS socket, context and SecureRandom classes.
- **tomcat-embed-core:**
  - TLS and PEM handling: `SSLUtilBase`, `JSSESupport`, `PEMFile`, the OpenSSL contexts and the `OpenSSLX509Certificate` classes.
  - Session IDs: `SessionIdGeneratorBase`.
  - Digests: `ConcurrentMessageDigest`, which covers MD5, SHA-1 and SHA-256.
  - Other: the credential handler, the AJP processor and `SSLValve`.
- **tomcat-embed-websocket:** `Util.java` and `WsWebSocketContainer.java`, which cover the SHA-1 handshake and TLS, and the digest authenticator, which uses MD5.
- **libb:** `Digests.java:11`.
- **spring-boot, spring-boot-autoconfigure and spring-boot-tomcat:** the SSL bundle code and the PEM certificate and private key parsers.
- **spring-core:** `DigestUtils`, which uses MD5, and the `AlternativeJdkIdGenerator` SecureRandom.

The inventory lists several findings on the same line in some files, such as `PEMFile`. I report each line once, so the claims below are fewer than the 88 findings.

```json
{"claims": [
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[192,192],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/realm/JNDIRealm.java","lines":[2764,2764],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/realm/JNDIRealm.java","lines":[2769,2769],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/realm/JNDIRealm.java","lines":[2804,2804],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-classic@1.5.38","file":"ch/qos/logback/classic/net/SimpleSSLSocketServer.java","lines":[91,91],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/AbstractSSLSocketAppender.java","lines":[61,61],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SSLConfigurableServerSocket.java","lines":[53,53],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SSLConfigurableSocket.java","lines":[54,54],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SSLContextFactoryBean.java","lines":[80,80],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SSLContextFactoryBean.java","lines":[81,81],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SSLParametersConfiguration.java","lines":[52,52],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SecureRandomFactoryBean.java","lines":[49,49],"algorithm":"SHA1PRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SecureRandomFactoryBean.java","lines":[50,50],"algorithm":"SHA1PRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/realm/SecretKeyCredentialHandler.java","lines":[73,73],"algorithm":"PBKDF2","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/util/SessionIdGeneratorBase.java","lines":[233,233],"algorithm":"SHA1PRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/util/SessionIdGeneratorBase.java","lines":[261,261],"algorithm":"SHA1PRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/util/SessionIdGeneratorBase.java","lines":[263,263],"algorithm":"SHA1PRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/util/SessionIdGeneratorBase.java","lines":[279,279],"algorithm":"SHA1PRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/valves/SSLValve.java","lines":[251,251],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/webresources/AbstractResource.java","lines":[148,148],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/coyote/ajp/AjpProcessor.java","lines":[1184,1184],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[671,671],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[674,674],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[679,679],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[722,722],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/SSLContextWrapper.java","lines":[70,70],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/SSLHostConfig.java","lines":[1559,1559],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/SSLUtilBase.java","lines":[552,552],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/SSLUtilBase.java","lines":[556,556],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/SSLUtilBase.java","lines":[562,562],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/SSLUtilBase.java","lines":[596,596],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/JSSESSLContext.java","lines":[45,45],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/JSSESSLContext.java","lines":[71,71],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/JSSESupport.java","lines":[132,132],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[124,124],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[329,329],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[406,406],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[407,407],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[408,408],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[527,527],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[528,528],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[593,593],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[615,615],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/OpenSSLContext.java","lines":[400,400],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/OpenSSLContext.java","lines":[553,553],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/OpenSSLX509Certificate.java","lines":[179,179],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/OpenSSLX509Certificate.java","lines":[182,183],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/panama/OpenSSLContext.java","lines":[598,598],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/panama/OpenSSLLibrary.java","lines":[243,243],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/panama/OpenSSLX509Certificate.java","lines":[179,179],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/panama/OpenSSLX509Certificate.java","lines":[182,183],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/security/ConcurrentMessageDigest.java","lines":[134,134],"algorithm":"unknown","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/security/ConcurrentMessageDigest.java","lines":[172,172],"algorithm":"unknown","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/DigestAuthenticator.java","lines":[158,158],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/Util.java","lines":[141,141],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/Util.java","lines":[150,150],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/WsWebSocketContainer.java","lines":[979,979],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.cbench.handlerspring/libb@1.0.0","file":"org/cbench/handlerspring/libb/Digests.java","lines":[11,11],"algorithm":"unknown","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot-autoconfigure@4.1.2","file":"org/springframework/boot/autoconfigure/ssl/CertificateMatcher.java","lines":[54,54],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot-tomcat@4.1.2","file":"org/springframework/boot/tomcat/SslConnectorCustomizer.java","lines":[138,138],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/SslManagerBundle.java","lines":[73,73],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemCertificateParser.java","lines":[77,77],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[244,244],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[253,253],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[442,442],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[445,445],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[447,447],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemSslStoreBundle.java","lines":[122,122],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework/spring-core@7.0.10","file":"org/springframework/util/AlternativeJdkIdGenerator.java","lines":[42,42],"algorithm":"SHA1PRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework/spring-core@7.0.10","file":"org/springframework/util/DigestUtils.java","lines":[115,115],"algorithm":"MD5","what":"hash","verdict":"unreachable"}
]}
```