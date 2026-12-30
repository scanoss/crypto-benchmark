The repository uses MD5 in six places and SHA-1 in none. I judged all six to be safe, non-cryptographic uses.

- **`app/wintray/tray.go:436`:** MD5 hashes the icon bytes to build a temp file name (`ollama_temp_icon_<hash>`). It is only a cache key. The code writes the file if it doesn't exist yet.
- **`server/upload.go:185` and `:230`:** MD5 builds the S3-style multipart etag (`md5-of-part-md5s` plus the part count) for the upload commit request. The scanner marks both unreachable. This is a checksum that the storage protocol requires. The blob's integrity is checked separately by the SHA-256 digest in `b.Digest`.
- **`transfer/upload.go:565`, `:634` and `:731`:** The same composite-etag and per-part MD5 scheme, used in the transfer upload path. The scanner marks all three unreachable.

I read `tray.go`, `server/upload.go` and the MD5 lines of `transfer/upload.go`. I did not check that the SHA-256 digest is actually verified in the `transfer` path. The "safe" verdict for those three rests on the MD5 only being a protocol etag.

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