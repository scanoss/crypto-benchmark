The only cryptography in the dependencies is in `libc`, and no call path from the entry point reaches it.

- `main()` in `app/main.go` only prints "hello".
- `run()` calls `liba.Seal`, which calls `libb.Seal`, which calls `libc.Mac`. Nothing calls `run()` from `main` or from anywhere else.
- `libc.Mac` (`libc/libc.go`, lines 11–13) computes an HMAC-SHA-256 with a hardcoded key. It is the only cryptographic use in any dependency, and it is unreachable.
- `liba` and `libb` contain no cryptographic calls of their own.

I did not run a build or call-graph tool, because Bash was denied. I traced the call chain by reading the five source files.

```json
{"claims": [{"component": "example.com/cbench/depth3/libc", "file": "libc.go", "lines": [11, 13], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}]}
```