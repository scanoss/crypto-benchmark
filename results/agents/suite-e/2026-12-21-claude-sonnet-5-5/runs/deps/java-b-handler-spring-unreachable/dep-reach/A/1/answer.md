The only cryptographic use in the dependencies is one SHA-256 digest in `libb`, and the application never reaches it.

- **The use:** `Digests.digest` in `libb` calls `MessageDigest.getInstance("SHA-256")` and then `md.digest(data)`. It is at lines 11–12 of `libb/src/main/java/org/cbench/handlerspring/libb/Digests.java`. The call is reached only through `liba`'s `Fingerprint.of`, which calls `Digests.digest`.
- **Why it is unreachable:** the only caller of `Fingerprint.of` is `FingerprintController.fingerprint`. That class has no `@RestController`, `@Controller` or `@Component` annotation, and its method has no request mapping. Spring therefore never registers it as a bean or routes `/fingerprint` to it. `Main.main` only starts Spring and then sends an HTTP request to `/fingerprint?data=hello`. No code calls `FingerprintController` directly. The only controller Spring registers is `HealthController`, which does no cryptography.
- **Not checked:** I read only the source files and did not run the application, so this conclusion comes from reading the code. The Spring Boot libraries sit in the classpath, but their sources aren't in the project tree, so I did not audit them.

```json
{"claims": [{"component": "pkg:maven/org.cbench.handlerspring/libb@1.0.0", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [11, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```