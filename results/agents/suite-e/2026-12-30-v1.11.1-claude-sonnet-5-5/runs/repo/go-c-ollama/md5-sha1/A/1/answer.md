MD5 appears in five places in the repository, and SHA-1 appears in none. My search matched `md5.`, `sha1.`, `crypto/md5` and `crypto/sha1`, and every hit was MD5. I read the code around each call but not the rest of the upload flow.

**Safe (nothing relies on the hash for security):**
- `app/wintray/tray.go:436` hashes the icon bytes to build a temporary file name. It is only a cache key.

**Unsafe (an integrity check on uploaded data):**
- `server/upload.go:185` builds a checksum from the parts' hashes and adds it to the commit request.
- `server/upload.go:230` hashes each part as it is uploaded.
- `transfer/upload.go:565` builds a composite hash over the parts.
- `transfer/upload.go:634` and `transfer/upload.go:731` hash each part as it is uploaded.

I marked the upload uses unsafe because the server is relying on MD5 to check that the data arrived intact. MD5 is collision-prone, so it is a weak choice for that. That is a judgement from the surrounding code, not something the code states.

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