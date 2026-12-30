I found one cryptographic use in the dependencies, and the application reaches it. I could not check the third-party crates (actix-web and its transitive dependencies), so any cryptography inside them is not covered.

**Reachable:** the app's `main` starts an actix server with a `/fingerprint` route. When run without `serve`, `main` also sends itself `GET /fingerprint?data=hello`. The handler calls `cbench_handler_actix_liba::fingerprint`. That calls `cbench_handler_actix_libb::digest`, which computes `Sha256::digest(data)` at `libb/src/lib.rs` line 4. So SHA-256 in `libb` is reachable.

**Unreachable:** I found no cryptographic use in the local crates that the entry point never calls.

**Not checked:** the third-party crates' sources are in `~/.cargo/registry`, which is outside the working directory, and my read access there was blocked. The app depends on actix-web 4.18.1 with default features off and only `macros` on, so TLS and similar features are likely not compiled in. I could not confirm that, and I report no uses there. To cover them, add that directory with `/add-dir` and I can scan the crates.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```