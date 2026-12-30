The repository uses MD5 in four places, all in upload and tray code. I found no SHA-1 use. I judged the multipart-upload etags "safe" because the digest is an S3-style checksum and the blob's SHA-256 digest is sent separately. I judged the tray-icon filename "unsafe" because it uses MD5 to name a file in the shared temp directory.

- **`app/wintray/tray.go:436`** is unsafe. `md5.Sum` of the icon bytes names a temp file (`ollama_temp_icon_<hash>`) in the shared temp directory. The code reuses that file if it already exists. A local attacker could therefore plant a file under a predictable name, and MD5 gives no protection against that. This is my judgement from the lines I read, since I did not read the rest of the function.
- **`server/upload.go:185-192`** is safe. It computes a composite MD5 over the part hashes and sends it as the `etag` query value in the commit request. It is an integrity checksum in the S3 multipart style, and the blob's own digest travels separately in the `digest` parameter.
- **`server/upload.go:230`** is safe. It hashes each part as it is uploaded, to build that etag.
- **`transfer/upload.go:565`** is safe. It builds the composite-MD5 etag for the final PUT, matching the file's own comment.
- **`transfer/upload.go:634` and `transfer/upload.go:731`** are safe. They hash each uploaded part inline through a `TeeReader`, to feed the composite etag.

```json
{"claims": [
{"component": "", "file": "app/wintray/tray.go", "lines": [436, 436], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "server/upload.go", "lines": [185, 192], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "server/upload.go", "lines": [230, 233], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "transfer/upload.go", "lines": [565, 565], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "transfer/upload.go", "lines": [634, 636], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "transfer/upload.go", "lines": [731, 732], "algorithm": "MD5", "what": "hash", "verdict": "safe"}
]}
```