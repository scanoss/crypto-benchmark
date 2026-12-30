The only cryptographic use I found in the dependencies is a SHA-256 hash in `libb`, and the application reaches it.

The call path is:
- `Main.main` starts the Spring application, and `FingerprintController.fingerprint` serves `/fingerprint`.
- That handler calls `Fingerprint.of` in `liba`.
- `Fingerprint.of` calls `Digests.digest` in `libb`.
- `Digests.digest` calls `MessageDigest.getInstance("SHA-256")` and then `md.digest(data)`.

When the app runs without `serve`, `Main` sends itself a request to `/fingerprint?data=hello`. So the path runs either way.

No dependency call is unreachable. `liba`'s `Fingerprint` only forwards to `libb`, and `HealthController` does no cryptography.

I read only the source of `liba`, `libb` and the app. The Spring jars in the classpath have no source in the project, so I didn't inspect them. Any cryptography inside them, such as TLS in the embedded server, isn't covered here.

```json
{"claims": [{"component": "org.cbench.handlerspring:libb", "file": "src/main/java/org/cbench/handlerspring/libb/Digests.java", "lines": [11, 12], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```