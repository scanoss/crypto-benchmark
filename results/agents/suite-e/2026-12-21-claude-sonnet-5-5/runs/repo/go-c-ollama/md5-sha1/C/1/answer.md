I found MD5 in six places and no SHA-1. All six are safe: none of them relies on the hash for security. I read the code around each call; I did not trace the server-side handling of the ETags.

- **`app/wintray/tray.go:436`, safe.** The MD5 of the icon bytes is only used to build a temp filename, `ollama_temp_icon_<hash>`. It works as a cache key, not as an integrity or authentication check.
- **`server/upload.go:185`, safe.** This builds the S3-style multipart ETag (`md5-of-part-digests` plus the part count) and sends it in the commit request. It is a format-compatibility checksum. Blob integrity is checked separately through `b.Digest`, which this code only passes along.
- **`server/upload.go:230`, safe.** This is the per-part MD5, fed through a TeeReader as the part uploads. It feeds the ETag above.
- **`transfer/upload.go:565`, safe.** This is the composite MD5 over the part hashes, which is the same ETag-style checksum.
- **`transfer/upload.go:634`, safe.** This is the per-part MD5 over the PATCH body, computed while the part uploads.
- **`transfer/upload.go:731`, safe.** This is the per-part MD5 over the CDN PUT body, computed while the part uploads.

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