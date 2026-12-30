The only dependency crypto I could see is one SHA-256 call in `libb`, and the application never reaches it from its entry point. The Spring and Tomcat jars aren't on this machine (the Maven repository directory in `classpath.txt` doesn't exist), so I couldn't check them. Any crypto they contain is not covered here.

- **The use:** `Digests.digest` in `libb` (`Digests.java`, line 80) calls `MessageDigest.getInstance("SHA-256")`. Line 81 then hashes the data. I report it as one claim at lines 80–81.
- **Call chain:** `Fingerprint.of` in `liba` calls `Digests.digest`. The only caller of `Fingerprint.of` is `FingerprintController.fingerprint`.
- **Why it's unreachable:** `FingerprintController` has no `@RestController` or `@GetMapping` annotation, so Spring never registers it. `Main` requests `/fingerprint`, but the only registered controller is `HealthController`, which serves `/health`. `run.txt` confirms it: the request to `/fingerprint?data=hello` returned a 404 Not Found. Nothing else in the application calls `FingerprintController.fingerprint`, so no path from `main` reaches the hash.

```json
{"claims": [{"component": "org.cbench.handlerspring:libb", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [80, 81], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```