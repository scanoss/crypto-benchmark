The only cryptographic use I could see in the dependencies is a SHA-256 hash in `libb`. No call path from the application's entry point reaches it, so it is unreachable.

- **The use:** `Digests.digest` in `libb` (`org.cbench.handlerspring:libb`) calls `MessageDigest.getInstance("SHA-256")` on line 80 and `md.digest(data)` on line 81. I report these as one use, spanning lines 80–81.
- **Where it is called from:** `liba`'s `Fingerprint.of` calls `Digests.digest`. The only caller of `Fingerprint.of` is `FingerprintController.fingerprint`.
- **Why nothing reaches it:** `FingerprintController` has no `@RestController`, `@Controller` or `@GetMapping` annotation, so Spring never registers it as a route. Nothing else in the application calls it.
- **Run output:** `Main` requests `/fingerprint?data=hello`, and `run.txt` records a 404 Not Found. That fits the controller never being wired in. The only live route is `/health`, which returns "ok" and does no cryptography.
- **`liba`:** it has no cryptographic call of its own. It only delegates to `libb`.

I could not inspect the Spring, Tomcat, Jackson and logging jars on the classpath. The Maven repository that `classpath.txt` points to (`<home>/.cache/cbench-suite-e/deps/m2`) doesn't exist here, and only the `liba` and `libb` sources are in the project. So the answer covers only `liba` and `libb`. Any cryptography inside the Spring or Tomcat jars, such as TLS code, is not reported and was not checked for reachability.

```json
{"claims": [{"component": "pkg:maven/org.cbench.handlerspring/libb@1.0.0", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [80, 81], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```