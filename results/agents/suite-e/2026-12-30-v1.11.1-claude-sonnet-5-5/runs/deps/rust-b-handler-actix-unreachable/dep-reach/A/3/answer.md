I found one cryptographic use in the dependencies, and the application never calls it.

- **Use:** `libb/src/lib.rs` line 4 computes SHA-256 with `Sha256::digest(data)`. `libb` is the `cbench-handler-actix-libb` crate, and it uses the `sha2` crate.
- **Call chain:** `libb::digest` is called only from `liba::fingerprint`. `liba::fingerprint` is called only from the `fingerprint` handler in `app/src/main.rs`.
- **Why it is unreachable:** that handler is marked `#[allow(dead_code)]` and is never registered. `main` routes only `/health`, which returns "ok". The `/fingerprint?data=hello` request made by the self-test therefore gets a 404, and the SHA-256 code never runs.

I did not check the transitive dependencies of `actix-web`, such as `sha1` or TLS crates. Bash was denied, and reads outside the project directory were blocked, so I couldn't open the registry sources. The `actix-web` dependency is declared with `default-features = false` and only the `macros` feature. That turns off the optional TLS, websocket and cookie features that would normally pull in crypto. I haven't confirmed that against the sources, so any crypto inside `actix-web`'s own dependencies is unchecked and not listed in the claims below.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```