Only one cryptographic use turned up in the dependencies, and the application never reaches it.

- **The use:** `libb`'s `Digests.digest` calls `MessageDigest.getInstance("SHA-256")` and then `md.digest(data)` at lines 11–12 of `Digests.java`. `liba`'s `Fingerprint.of` calls it.
- **Why it is unreachable:** `Fingerprint.of` is called only from `FingerprintController.fingerprint`. That class has no `@RestController`, `@Component` or `@RequestMapping` annotation, so Spring never registers it. Nothing else in the app calls it, and `Main` never touches it.
- **What actually runs:** `Main` starts Spring and sends a request to `/fingerprint`. Only `HealthController` is registered, and it serves just `/health` with no crypto. The `/fingerprint` request therefore never reaches `Digests`.
- **What I did not check:** the Spring, Tomcat, Jackson and logging jars are on the classpath as compiled jars only. I had no source for them and read nothing inside them, so I report no crypto uses there.

```json
{"claims": [{"component": "pkg:maven/org.cbench.handlerspring/libb@1.0.0", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [11, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```