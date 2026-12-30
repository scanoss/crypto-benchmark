The application reaches one cryptographic use in its dependencies. I found no other use, but I could only read part of the dependency tree.

- **Reachable:** `main` registers the `/fingerprint` route. When the program runs without `serve`, it sends itself a request to `/fingerprint?data=hello`. The handler calls `cbench_handler_actix_liba::fingerprint`, which calls `cbench_handler_actix_libb::digest`. That function calls `Sha256::digest(data)` in `libb/src/lib.rs` at line 4. The recorded output in `run.txt` is `2cf24dba…9824`, which is the SHA-256 of "hello".
- **Unreachable:** I found no unreachable use in what I could read.
- **Not checked:** Bash and reads outside the project directory were denied. That means I could not open the vendored or registry sources of `actix-web`, `sha2` or the other transitive crates. Any hashing, random-number or other crypto calls inside them, such as SHA-1 for WebSocket handshakes, are not reported. The `actix-web` dependency turns off default features, which makes TLS and cookie crypto unlikely. I did not verify that.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```