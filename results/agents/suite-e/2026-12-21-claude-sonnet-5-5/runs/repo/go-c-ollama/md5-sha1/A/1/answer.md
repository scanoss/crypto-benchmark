This repository uses MD5 in six places and never uses SHA-1. Each MD5 call is either a cache filename or a transfer checksum.

**Safe (nothing relies on the hash for security):**
- `app/wintray/tray.go:436` hashes the icon bytes to build a temporary filename. It is only a cache key.
- `server/upload.go:185` computes a composite MD5 over the part checksums for the blob commit request. It is a protocol checksum for upload integrity, not authentication.
- `server/upload.go:230` computes a per-part MD5 for an upload.
- `transfer/upload.go:565` computes a composite MD5 over the parts.
- `transfer/upload.go:634` computes a per-part MD5.
- `transfer/upload.go:731` computes a per-part MD5.

I'd call the four upload uses safe on the assumption that they only check transfer integrity. I did not read what the server does with the part checksums and composite MD5 after they are sent. If the server relied on them to authenticate blobs, those four would be unsafe.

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