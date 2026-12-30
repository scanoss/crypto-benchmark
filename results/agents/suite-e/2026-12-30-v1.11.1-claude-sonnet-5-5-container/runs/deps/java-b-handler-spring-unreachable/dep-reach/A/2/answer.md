The only cryptography I found in the dependencies is the SHA-256 digest in `libb`, and the application never reaches it from its entry point.

- **The call:** `Digests.digest` in `libb` (`Digests.java`, lines 80–81) computes SHA-256 with `MessageDigest.getInstance("SHA-256")` and `md.digest(data)`.
- **Who calls it:** `liba`'s `Fingerprint.of` calls `Digests.digest`. The only caller of `Fingerprint.of` is `FingerprintController.fingerprint`.
- **Why it's unreachable:** `FingerprintController` has no `@RestController` or `@GetMapping` annotation, so Spring never registers it as a route. Nothing in `Main` or `HealthController` calls it either. `run.txt` agrees: the request to `/fingerprint` returned 404.
- **Not audited:** the Spring, Tomcat and logging jars are on the classpath, but their source isn't in the project. I did not inspect them, so I report no uses there.

I used the source files in the project directory. The 404 in `run.txt` is a recorded run, not one I made.

```json
{"claims": [{"component": "org.cbench.handlerspring:libb", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [80, 81], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```