The scanner reports no call path as "reachable" for any dependency crypto. It marks 56 findings "unreachable" and 40 "unknown", which means it could not decide them. I did not mark any "unknown" finding as reachable, because no tool output supports that. Those claims have an empty verdict, so the reachable side of your question stays open. I treated duplicate findings on the same line as one use, and I left out three "unknown" findings that are variable declarations, not calls: `SSLHostConfig` line 1559 and `OpenSSLX509Certificate` line 179 (in both the `openssl` and `openssl/panama` packages).

**Unreachable (56 findings, 47 uses after merging duplicates):**
- **logback-classic and logback-core:**
  - The TLS socket server and appender code.
  - `SSLContext` creation.
  - `SHA1PRNG`.
  - MD5 in `MD5Util`.
- **tomcat-embed-core:**
  - `SSLValve` certificate parsing.
  - The PEM file handling: AES and DES decryption, key factories, MD5 and PBKDF2.
  - `SecretKeyCredentialHandler` (PBKDF2).
  - The two `OpenSSLX509Certificate.verify` calls.
- **tomcat-embed-websocket:**
  - Digest authentication.
  - `SHA1PRNG`.
  - TLS context creation.
- **Spring Boot and spring-core:**
  - PEM certificate and key parsing.
  - SHA-1 in `ApplicationTemp`.
  - MD5 in `DigestUtils`.
  - `Signature` in `CertificateMatcher`.
  - `SecureRandom` in `AlternativeJdkIdGenerator`.
- **libb:** the SHA-256 digest in `Digests`.

**Unknown (empty verdict):** these are in tomcat-embed-core. They cover session ID generation, certificate and CRL handling, TLS context setup, and the SHA-256, SHA-1 and MD5 digests.

```json
{"claims": [
{"component":"pkg:maven/ch.qos.logback/logback-classic@1.5.38","file":"ch/qos/logback/classic/net/SimpleSSLSocketServer.java","lines":[91,91],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-classic@1.5.38","file":"ch/qos/logback/classic/net/SimpleSocketServer.java","lines":[100,100],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/AbstractSSLSocketAppender.java","lines":[61,61],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/AbstractSocketAppender.java","lines":[235,235],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SSLConfigurableServerSocket.java","lines":[53,53],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SSLConfigurableSocket.java","lines":[54,54],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SSLContextFactoryBean.java","lines":[80,80],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SSLContextFactoryBean.java","lines":[81,81],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SSLParametersConfiguration.java","lines":[52,52],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SecureRandomFactoryBean.java","lines":[49,49],"algorithm":"SHA1PRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/net/ssl/SecureRandomFactoryBean.java","lines":[50,50],"algorithm":"SHA1PRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/ch.qos.logback/logback-core@1.5.38","file":"ch/qos/logback/core/util/MD5Util.java","lines":[29,29],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/realm/SecretKeyCredentialHandler.java","lines":[73,73],"algorithm":"PBKDF2","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/valves/SSLValve.java","lines":[251,251],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[722,722],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/SSLContextWrapper.java","lines":[70,70],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/JSSESSLContext.java","lines":[71,71],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[124,124],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[329,329],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[406,406],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[407,407],"algorithm":"AES","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[527,527],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[566,566],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[574,574],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[593,593],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/PEMFile.java","lines":[615,615],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/OpenSSLX509Certificate.java","lines":[145,145],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/panama/OpenSSLX509Certificate.java","lines":[145,145],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/DigestAuthenticator.java","lines":[158,158],"algorithm":"unknown","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/Util.java","lines":[141,141],"algorithm":"SHA1PRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/Util.java","lines":[150,150],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-websocket@11.0.27","file":"org/apache/tomcat/websocket/WsWebSocketContainer.java","lines":[979,979],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.cbench.handlerspring/libb@1.0.0","file":"org/cbench/handlerspring/libb/Digests.java","lines":[11,11],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot-autoconfigure@4.1.2","file":"org/springframework/boot/autoconfigure/ssl/CertificateMatcher.java","lines":[54,54],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot-tomcat@4.1.2","file":"org/springframework/boot/tomcat/SslConnectorCustomizer.java","lines":[138,138],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/SslManagerBundle.java","lines":[73,73],"algorithm":"unknown","what":"protocol","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemCertificateParser.java","lines":[77,77],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[244,244],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[253,253],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[442,442],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[445,445],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/ssl/pem/PemPrivateKeyParser.java","lines":[447,447],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework.boot/spring-boot@4.1.2","file":"org/springframework/boot/system/ApplicationTemp.java","lines":[192,192],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework/spring-core@7.0.10","file":"org/springframework/util/AlternativeJdkIdGenerator.java","lines":[42,42],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:maven/org.springframework/spring-core@7.0.10","file":"org/springframework/util/DigestUtils.java","lines":[115,115],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/realm/JNDIRealm.java","lines":[2764,2764],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/realm/JNDIRealm.java","lines":[2769,2769],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/realm/JNDIRealm.java","lines":[2804,2804],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/util/SessionIdGeneratorBase.java","lines":[233,233],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/util/SessionIdGeneratorBase.java","lines":[261,261],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/util/SessionIdGeneratorBase.java","lines":[263,263],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/util/SessionIdGeneratorBase.java","lines":[279,279],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/catalina/webresources/AbstractResource.java","lines":[148,148],"algorithm":"SHA-256","what":"hash","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/coyote/ajp/AjpProcessor.java","lines":[1184,1184],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[671,671],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[674,674],"algorithm":"SHA-256","what":"hash","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/AbstractEndpoint.java","lines":[679,679],"algorithm":"SHA-1","what":"hash","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/SSLUtilBase.java","lines":[552,552],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/SSLUtilBase.java","lines":[556,556],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/SSLUtilBase.java","lines":[562,562],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/SSLUtilBase.java","lines":[596,596],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/JSSESSLContext.java","lines":[45,45],"algorithm":"unknown","what":"protocol","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/jsse/JSSESupport.java","lines":[132,132],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/OpenSSLContext.java","lines":[400,400],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/OpenSSLContext.java","lines":[553,553],"algorithm":"unknown","what":"key","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/OpenSSLX509Certificate.java","lines":[182,183],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/panama/OpenSSLContext.java","lines":[598,598],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/panama/OpenSSLContext.java","lines":[1217,1217],"algorithm":"unknown","what":"key","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/panama/OpenSSLLibrary.java","lines":[243,243],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/net/openssl/panama/OpenSSLX509Certificate.java","lines":[182,183],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/security/ConcurrentMessageDigest.java","lines":[134,134],"algorithm":"unknown","what":"hash","verdict":""},
{"component":"pkg:maven/org.apache.tomcat.embed/tomcat-embed-core@11.0.27","file":"org/apache/tomcat/util/security/ConcurrentMessageDigest.java","lines":[172,172],"algorithm":"unknown","what":"hash","verdict":""}
]}
```