The repository calls MD5 in three Go files and never uses SHA-1. The upload checksums are integrity checks sent to a registry or CDN, and I judged them unsafe because the server may rely on them to accept an upload. The temp-icon filename is safe. I read the code around each call but did not trace what the remote side does with the checksums.

- **`app/wintray/tray.go:436`** is safe. It hashes the icon bytes only to build a temp filename (`ollama_temp_icon_<hash>`), so nothing depends on it for security.
- **`server/upload.go:185`** is unsafe. It computes an MD5 over the per-part sums and adds it to the commit request as a checksum.
- **`server/upload.go:230`** is unsafe. It computes an MD5 of each uploaded part while streaming it to the server, for integrity verification.
- **`transfer/upload.go:565`** is unsafe. It builds a composite MD5 from the part hashes, for upload integrity.
- **`transfer/upload.go:634`** is unsafe. It computes a per-part MD5 over a body sent in a PATCH upload.
- **`transfer/upload.go:731`** is unsafe. It computes a per-part MD5 over a body sent in a PUT to the CDN.

```json
{"claims": [
{"component": "", "file": "app/wintray/tray.go", "lines": [436, 436], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "server/upload.go", "lines": [185, 185], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "server/upload.go", "lines": [230, 230], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "transfer/upload.go", "lines": [565, 565], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "transfer/upload.go", "lines": [634, 634], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "transfer/upload.go", "lines": [731, 731], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"}
]}
```