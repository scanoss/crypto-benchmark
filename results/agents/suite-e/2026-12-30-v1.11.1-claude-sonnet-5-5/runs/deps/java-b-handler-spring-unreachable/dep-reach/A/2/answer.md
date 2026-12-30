The only cryptographic use I found in the dependencies is a SHA-256 hash in `libb`, and the application's entry point never reaches it.

- **The call:** `libb`'s `Digests.digest` (line 80) calls `MessageDigest.getInstance("SHA-256")`. `liba`'s `Fingerprint.of` calls `Digests.digest`, and `FingerprintController.fingerprint` calls `Fingerprint.of`.
- **Why it is unreachable:** `FingerprintController` has no `@RestController` or `@GetMapping` annotation, and nothing else calls it. Spring never routes a request to it. The one `@RestController` is `HealthController`, which only serves `/health` and returns "ok". `Main` requests `/fingerprint?data=hello`, and `run.txt` records the result as a 404 Not Found.
- **Not covered:** I could not open the third-party jars (Spring Boot, Tomcat, Jackson, Logback and similar). Their sources are not in the project directory, and my attempt to list the Maven repository was denied. So I report no cryptographic uses from those libraries. I have not checked them, so Tomcat's TLS code, for example, is neither confirmed nor ruled out.

```json
{"claims": [{"component": "org.cbench.handlerspring:libb", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [80, 81], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```