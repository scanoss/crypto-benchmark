I found six MD5 uses in the project's Go code and no SHA-1 uses. The scanner reports no SHA-1 findings, and I did not run a separate search for it. I read the code around each MD5 call. In all six, nothing relies on the hash for security, so I marked them all "safe".

- **`app/wintray/tray.go:436`**: MD5 hashes the icon bytes to build a temp filename (`ollama_temp_icon_<hash>`). It works only as a cache key, so it is safe.
- **`server/upload.go:185`**: MD5 hashes the per-part sums into an S3-style multipart ETag (`<md5>-<parts>`). The ETag is sent on the commit request. The blob's real integrity check is the separate `digest` value, so this is safe.
- **`server/upload.go:230`**: MD5 hashes each uploaded part as it streams out, to feed that ETag. It is safe.
- **`transfer/upload.go:565`**: MD5 hashes the per-part hashes into the composite ETag for the finalize request. It is safe.
- **`transfer/upload.go:634`**: MD5 hashes each part to feed the composite ETag. It is safe.
- **`transfer/upload.go:731`**: MD5 hashes each part sent to the CDN, to feed the composite ETag. It is safe.

```json
{"claims": [
{"component": "", "file": "app/wintray/tray.go", "lines": [436, 436], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "server/upload.go", "lines": [185, 185], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "server/upload.go", "lines": [230, 230], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "transfer/upload.go", "lines": [565, 565], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "transfer/upload.go", "lines": [634, 634], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "transfer/upload.go", "lines": [731, 731], "algorithm": "MD5", "what": "hash", "verdict": "safe"}
]}
```