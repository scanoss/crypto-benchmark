The only dependency source I could inspect is the project's own two libraries. The third-party jars on the classpath (Spring, Tomcat, Jackson, logback and others) aren't installed here. The Maven repository path in `classpath.txt` doesn't exist on this machine. I can't report any cryptography inside those jars, because I haven't seen any.

**Reachable**
- `libb` (`org.cbench.handlerspring:libb`), `Digests.java` line 85, calls `MessageDigest.getInstance("SHA-256")`. Line 86, `md.digest(data)`, computes the hash. I report both lines as one SHA-256 use.
- The call path runs from `Main.main`, which starts Spring Boot. In the default mode it sends a request to `/fingerprint`. That request reaches `FingerprintController.fingerprint`, which calls `Fingerprint.of` in `liba`. That calls `Digests.digest`.

**Unreachable**
- I found no cryptographic use in the dependency sources that the application never reaches.
- `liba`'s `Fingerprint.java` makes no cryptographic call of its own. It only passes the data on to `Digests.digest`.

```json
{"claims": [{"component": "org.cbench.handlerspring:libb", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [85, 86], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```