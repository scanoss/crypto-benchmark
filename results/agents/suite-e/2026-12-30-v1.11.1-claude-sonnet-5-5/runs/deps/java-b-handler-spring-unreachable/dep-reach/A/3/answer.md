The only cryptography I found in the dependencies is one SHA-256 call in `libb`. The application never reaches it, so I marked it unreachable.

- **The use:** `Digests.digest` in `libb` calls `MessageDigest.getInstance("SHA-256")` and then `md.digest(data)`. Both calls are in `libb/src/main/java/org/cbench/handlerspring/libb/Digests.java` at lines 11–12.
- **Who calls it:** `liba`'s `Fingerprint.of` is the only caller of `Digests.digest`. `FingerprintController.fingerprint` in the application is the only caller of `Fingerprint.of`.
- **Why nothing reaches it:** `FingerprintController` has no `@RestController`, `@Component` or `@GetMapping` annotation, so Spring never registers it as a bean or maps a URL to it. Nothing else in the application calls it either. The only controller Spring sees is `HealthController`, which returns "ok" and does no cryptography.
- **`Main`:** In `Main.main`, the request to `/fingerprint?data=hello` has no handler behind it. It never runs the hash.

I read the source only for `liba`, `libb` and the application. The other classpath entries (Spring, Tomcat, Logback, Jackson and so on) are binary jars, and I didn't search them for cryptographic calls. They aren't in the list below.

```json
{"claims": [{"component": "pkg:maven/org.cbench.handlerspring/libb@1.0.0", "file": "libb/src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [11, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```

Two details in that claim: `file` is the source path inside the `libb` project folder, since the jar holds no source files. `component` is my own Maven package URL for `libb`, built from its group, name and version.