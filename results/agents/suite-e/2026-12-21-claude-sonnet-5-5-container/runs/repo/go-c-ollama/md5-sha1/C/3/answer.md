The repository uses MD5 in six places and SHA-1 in none. The inventory search found no SHA-1 findings, and a grep of the Go files for `sha1` and `md5` turned up nothing else. I read the code around each MD5 call and judged all six safe.

- **`app/wintray/tray.go:436`:** the MD5 of the icon bytes only builds a temp filename, `ollama_temp_icon_<hash>`, so the same icon maps to the same file. Nothing relies on it for security, so it is safe.
- **`server/upload.go:185` and `:230`, `transfer/upload.go:565`, `:634` and `:731`:** these compute the S3-style multipart ETag, the MD5 of the part MD5s plus the part count. It is sent as the `etag` parameter when the upload is finalized, and it is also used to check parts. The blob's integrity and identity come from the separate `digest` value (a sha256 digest). That makes the MD5 a protocol-compatibility checksum rather than a security control, so these are safe.

```json
{"claims": [
{"component": "", "file": "app/wintray/tray.go", "lines": [436, 436], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "server/upload.go", "lines": [185, 192], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "server/upload.go", "lines": [230, 233], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "transfer/upload.go", "lines": [565, 565], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "transfer/upload.go", "lines": [634, 636], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "transfer/upload.go", "lines": [731, 733], "algorithm": "MD5", "what": "hash", "verdict": "safe"}
]}
```