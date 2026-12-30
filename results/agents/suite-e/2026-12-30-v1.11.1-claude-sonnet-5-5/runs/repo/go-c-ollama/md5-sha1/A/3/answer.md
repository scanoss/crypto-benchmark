The repository uses MD5 in three files. I found no SHA-1 calls. All the MD5 uses are in non-security roles, so I marked each one "safe".

- **`app/wintray/tray.go:436`:** `md5.Sum` hashes the icon bytes. The hash only names a temporary icon file (`ollama_temp_icon_<hash>`). It works as a cache key, and nothing relies on it for security.
- **`server/upload.go:185`:** `md5.New` builds a composite S3-style multipart etag from the per-part digests. The etag is sent in the commit request. It is a protocol checksum, not an authentication check.
- **`server/upload.go:230`:** `md5.New` hashes each part while it uploads, as a per-part checksum. The result is stored in `part.Hash` (line 305) and later feeds the composite etag.
- **`transfer/upload.go:565`:** `md5.New` builds the composite etag for the final PUT.
- **`transfer/upload.go:634`:** `md5.New` hashes each uploaded part as it streams through. This is the per-part hash for the etag.
- **`transfer/upload.go:731`:** `md5.New` does the same for the second per-part upload path.

The upload code uses MD5 only because the multipart etag format requires it. The blob's integrity digest is a separate field (`digest`), and I didn't look at how it is computed.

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