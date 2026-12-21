The only cryptography I could see in the dependencies is one SHA-256 hash in `libb`, and the application reaches it.

- **Reachable:** `GET /fingerprint` in `FingerprintController` calls `Fingerprint.of`, which calls `Digests.digest`. That method runs `MessageDigest.getInstance("SHA-256")` and `md.digest(data)`, so the use is at `Digests.java` lines 11–12. `Main.java` is the Spring Boot entry point, and I didn't open it. I treated the controller as reachable because Spring registers it at startup.
- **Unreachable:** I found nothing. `liba` has no cryptographic call of its own; it only passes data to `libb`. `HealthController` has no cryptography.
- **Not covered:** I did not search the third-party jars on the classpath, such as Tomcat, Spring and Logback. The environment gave me only their compiled `.jar` files, not their source. So I can't report any cryptographic use inside them, reachable or not, and the list may be incomplete for those jars.

```json
{"claims": [{"component": "org.cbench.handlerspring:libb", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [11, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```