I found MD5 in four files and no SHA-1 calls in the Go source. All five MD5 uses are non-security. None of them is an authentication, signature or integrity decision.

- **`app/wintray/tray.go:436`** is safe. It hashes icon bytes to build a temp filename, so the hash is only a cache key.
- **`server/upload.go:185-192`** is safe. It computes an S3-style multipart etag from the part hashes and sends it in the commit request. The digest parameter sent alongside it is separate.
- **`server/upload.go:230`** is safe. It hashes the part stream as it is uploaded, to feed that etag.
- **`transfer/upload.go:565`** is safe. It builds the composite MD5 etag for the final PUT.
- **`transfer/upload.go:634` and `transfer/upload.go:731`** are safe. Each hashes a part stream inline, to feed the composite etag.

I did not count the "md5:" string in `server/gguf_metadata_test.go:316` or the match in `integration/audio_test_data_test.go` as uses. The first is only test input and the second is test data.

```json
{"claims": [
{"component": "", "file": "app/wintray/tray.go", "lines": [436, 436], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "server/upload.go", "lines": [185, 192], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "server/upload.go", "lines": [230, 233], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "transfer/upload.go", "lines": [565, 565], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "transfer/upload.go", "lines": [634, 634], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "transfer/upload.go", "lines": [731, 731], "algorithm": "MD5", "what": "hash", "verdict": "safe"}
]}
```