The only cryptographic use I found in the dependencies is a SHA-256 digest in `libb`, and the application reaches it.

The call path is:
- `main` registers the `/fingerprint` route.
- The `fingerprint` handler in `app/src/main.rs` calls `cbench_handler_actix_liba::fingerprint`.
- That calls `cbench_handler_actix_libb::digest`.
- `digest` runs `Sha256::digest(data)` at `libb/src/lib.rs` line 5.

The no-argument run path also reaches it. In that mode the app sends itself `GET /fingerprint?data=hello`.

I could not inspect the third-party crates. The Cargo registry sources aren't on this machine, and I had no network access. That covers `sha2` itself and the other crates in `Cargo.lock`, such as `actix-web`, `actix-http` and `tokio`. So I report no unreachable uses, but I have not ruled any out. I can only say none showed up in the sources I read. `actix-web` is built with default features off, which makes TLS or other crypto features unlikely to be enabled.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [5, 5], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```