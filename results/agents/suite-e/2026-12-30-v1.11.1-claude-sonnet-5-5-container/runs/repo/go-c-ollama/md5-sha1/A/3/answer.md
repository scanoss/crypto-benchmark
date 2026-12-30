MD5 appears in four files. I found no SHA-1 calls. In every place, MD5 serves as a cache key or an S3-style multipart ETag, and nothing relies on it for security. I read the code around each call. I didn't check what the server does with the ETag.

- **`app/wintray/tray.go:436`** uses MD5 to name a temporary icon file. It's only a cache filename, so it is safe.
- **`server/upload.go:185`** builds the multipart ETag (`md5-N`) from the part hashes. It's an upload-protocol checksum, and the blob's integrity comes from the separate SHA-256 `digest` parameter. I rated it safe.
- **`server/upload.go:230`** hashes a part while it uploads. It feeds the ETag above, so it is safe.
- **`transfer/upload.go:565`** is the composite ETag for the upload commit. It's the same protocol checksum, so it is safe.
- **`transfer/upload.go:634`** and **`transfer/upload.go:731`** hash each uploaded part, and the results feed the composite ETag. Both are safe.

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