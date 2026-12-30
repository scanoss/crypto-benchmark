Only two uses of cryptography sit in the dependencies, both in `libb`. The application's entry point reaches one of them.

The call chain is `app/main.go` `main` → `liba.Sign` → `libb.Sign`.

- **Reachable:** `libb/codec.go` line 12 calls `hmac.New(sha256.New, key)`, which is HMAC-SHA256. The `sha256.New` there is passed as an argument, so I counted it as part of the HMAC use and not as a separate hash call.
- **Unreachable:** `libb/codec.go` line 26 calls `sha1.Sum` inside `LegacyDigest`. Nothing in the application or in `liba` calls that function.

`libb.Checksum` is reachable from `liba` but does no cryptography; it is a plain XOR. I read all three source files (`app/main.go`, `liba/liba.go`, `libb/codec.go`) but did not build or run anything.

```json
{"claims": [
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [12, 12], "algorithm": "HMAC", "what": "mac", "verdict": "reachable"},
{"component": "example.com/cbench/deadfn/libb", "file": "codec.go", "lines": [26, 26], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```