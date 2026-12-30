The only cryptographic use I could see is a SHA-256 hash in `libb`, and it is reachable from the entry point.

- **Call path:** `main` registers the `/fingerprint` route. That handler calls `cbench_handler_actix_liba::fingerprint`, which calls `cbench_handler_actix_libb::digest`. `digest` runs `Sha256::digest(data)` at `libb/src/lib.rs` line 7.
- **Runtime check:** without the `serve` argument, `main` sends one request to `/fingerprint?data=hello` and prints the result, so this path runs on every launch. `run.txt` holds `2cf24dba…9824`, which is the SHA-256 of "hello".
- **Source not available:** the dependency sources for `sha2` (0.10.8) and `actix-web` (4.18.1) with its transitive crates are not on this machine. `Cargo.lock` lists 123 packages, but I found no registry directory. So I could not read any code inside them. That includes the SHA-256 implementation behind `Sha256::digest` and anything in `actix-http` that might hash.
- **Scope:** I report no other uses, because I did not see any through a tool. There are therefore no "unreachable" claims.
- **Not claimed:** `actix-web` is built with default features off, so I would not expect TLS or similar. I did not verify that.

```json
{"claims": [{"component": "cbench-handler-actix-libb", "file": "src/lib.rs", "lines": [7, 7], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```