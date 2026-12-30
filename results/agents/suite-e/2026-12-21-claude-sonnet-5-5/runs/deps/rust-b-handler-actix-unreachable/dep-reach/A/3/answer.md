I found one cryptographic use in the dependencies, and the application never reaches it. I could only read the project directory, so I did not look at the source of the transitive crates that actix-web pulls in. Any cryptography in them is unchecked.

- **The use:** `libb/src/lib.rs` line 4 calls `Sha256::digest(data)` from the `sha2` crate. `libb` is the `cbench_handler_actix_libb` crate, which `liba` calls.
- **The call chain:** `liba::fingerprint` calls `libb::digest`. In `app/src/main.rs`, the only caller of `liba::fingerprint` is the `fingerprint` handler. That handler is marked `#[allow(dead_code)]`.
- **Why it is unreachable:** `main` registers only `/health`, and the `fingerprint` handler is never added to the `App`. No path from `main` runs the SHA-256 call. The run log (`run.txt`) shows `404`, which matches this.
- **actix-web features:** `app/Cargo.toml` sets `default-features = false` with only the `macros` feature, so TLS and similar features are not enabled.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```