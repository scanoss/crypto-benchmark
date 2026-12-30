I could only inspect the local modules. The third-party dependencies (gin, quic-go, x/crypto and the rest) aren't installed here: there is no module cache or vendor directory. I can't report any cryptographic use inside them, because I haven't seen their source.

Only one dependency use is visible. In `libb/libb.go`, `Digest` calls `sha256.Sum256(data)` at line 6. It is reachable from the entry point through this chain:
- `main` registers the `/fingerprint` handler.
- The handler calls `liba.Fingerprint`.
- `liba.Fingerprint` calls `libb.Digest`.

The program's recorded output, a 200 status and the SHA-256 of "hello", agrees with this.

```json
{"claims": [{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"}]}
```