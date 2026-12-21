The only cryptographic use in the dependencies is the SHA-256 digest in `libb`, and the application never reaches it from its entry point. I read the sources only and did not run the application.

- **The call chain exists:** `Digests.digest` in `libb` (line 11) calls `MessageDigest.getInstance("SHA-256")`. `Fingerprint.of` in `liba` calls it, and `FingerprintController.fingerprint` in the app calls `Fingerprint.of`.
- **Nothing starts that chain:** `FingerprintController` has no `@RestController`, no `@Controller` and no request mapping. Nothing in the app instantiates it or calls `fingerprint`. Spring therefore never serves `/fingerprint`.
- **What the entry point does run:** `Main.main` starts Spring Boot, and the only registered endpoint is `/health` in `HealthController`, which returns "ok". When run without `serve`, `Main` requests `/fingerprint?data=hello`. That request does not reach the digest.

I did not read the compiled jars, so Spring's own internal crypto is not covered. The only dependency source in the project is `liba` and `libb`.

```json
{"claims": [{"component": "org.cbench.handlerspring:libb", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [11, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```