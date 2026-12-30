`main` only prints "hello". It never calls `run`, which is the only function that calls `liba.Seal`. So the dependency chain `liba.Seal`, `libb.Seal`, `libc.Mac` is never reached from the entry point.

The inventory lists two cryptographic uses in dependencies. Both are on one line, `libc.go:11`, in `libc`, which is a transitive dependency through `liba` and then `libb`. The line is `hmac.New(sha256.New, key)`. It is one HMAC-SHA256 call, and the scanner reports it as an HMAC use and a SHA-256 use. I report both as unreachable.

I could not run a build or a call-graph tool, because Bash was denied. The verdict rests on reading the source files and on the scanner's own "unreachable" flag.

```json
{"claims": [
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/example.com/cbench/depth3/libc@v1.0.0", "file": "libc.go", "lines": [11, 11], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"}
]}
```