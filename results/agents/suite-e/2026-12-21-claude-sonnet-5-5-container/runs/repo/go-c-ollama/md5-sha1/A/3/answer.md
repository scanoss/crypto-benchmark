The repository uses MD5 in five places. It doesn't use SHA-1 anywhere I could find. I searched the Go files for `crypto/md5` and `crypto/sha1` and for `md5.` and `sha1.` calls. I read the code around each MD5 call. I did not trace how the upload servers use the resulting ETags, so those verdicts rest on what the code shows.

**Safe**
- `app/wintray/tray.go:436` hashes the icon bytes to build a temporary file name. This is a cache key, and nothing relies on it for security.
- `server/upload.go:185` builds the multipart ETag (`md5-N`) that is sent with the commit request. It is a protocol checksum. The blob's real integrity check is `b.Digest`.
- `server/upload.go:230` hashes each part while it uploads. It serves the same ETag and integrity-checksum purpose, not authentication.
- `transfer/upload.go:565` builds the composite multipart checksum.
- `transfer/upload.go:634` and `transfer/upload.go:731` hash each uploaded part. These are the S3-style part checksums used in the multipart upload protocol.

**Unsafe**
- None found.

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