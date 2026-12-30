The only cryptographic use I found in the dependencies is a SHA-256 hash in `libb`, and the application never calls it. I could not read the vendored crate sources because the cargo registry is outside the allowed directories. I also could not run any commands, so this rests on reading the source files and `Cargo.lock`.

- **The use:** `libb/src/lib.rs` line 4 calls `Sha256::digest(data)`. `liba::fingerprint` calls it, and `main.rs` line 18 calls `liba::fingerprint`, but only from the `fingerprint` handler.
- **Why it is unreachable:** `main.rs` marks that handler `#[allow(dead_code)]`, and line 36 registers only `/health`. No call path from `main` reaches it. The `run.txt` file reads "404", which fits `/fingerprint` not being served.
- **Other crypto in the lockfile:** The only other crypto-related crates in `Cargo.lock` are `sha2`, `digest`, `crypto-common` and `block-buffer`. These are the SHA-256 implementation and its building blocks, not separate calls. I did not read their sources, so I report no further uses in them. There is no TLS, `ring`, `openssl` or MAC crate in the lockfile.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [4, 4], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}]}
```