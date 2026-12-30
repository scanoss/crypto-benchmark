The only cryptographic use I could see in the dependencies is unreachable from the entry point.

- **The use:** `libb`'s `Digests.digest` calls `MessageDigest.getInstance("SHA-256")` at line 80 of `Digests.java`. `liba`'s `Fingerprint.of` calls it.
- **Why it's unreachable:** the only caller of `Fingerprint.of` is `FingerprintController.fingerprint`. That class has no `@RestController` or mapping annotation, and nothing else instantiates or calls it. `Main` only starts Spring Boot, and the only Spring controller (`HealthController`) returns "ok". `run.txt` agrees: a request to `/fingerprint?data=hello` returned 404.
- **Not checked:** the Spring, Tomcat, Jackson and logging jars listed in `classpath.txt` aren't on this machine, because the Maven cache path doesn't exist. I couldn't inspect them, so I report no uses there.

```json
{"claims": [{"component": "org.cbench.handlerspring:libb", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [80, 81], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```