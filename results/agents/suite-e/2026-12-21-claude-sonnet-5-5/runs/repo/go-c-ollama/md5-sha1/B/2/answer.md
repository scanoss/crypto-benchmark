MD5 is used in six places, and SHA-1 isn't used anywhere. I judged "safe" or "unsafe" from the matched call and its call chain. The tools show only the matched line, not the surrounding source, so those judgments are inferences.

- **`app/wintray/tray.go:436`** (`md5.Sum(iconBytes)`): safe. The call chain goes through `iconBytesToFilePath`, so the hash looks like a name or cache key for a temporary icon file. Nothing relies on it for security.
- **`server/upload.go:185` and `:230`** (`md5.New()` in the blob upload and its part upload): safe. These look like checksums of upload data for transfer integrity, not authentication. A separate hash, probably SHA-256, would be what identifies the blob.
- **`transfer/upload.go:565`, `:634` and `:731`** (a composite MD5 and per-part MD5s in the chunked upload to a CDN): safe. They look like multipart-upload part checksums, S3-style, which detect corruption in transit and don't protect against an attacker.

I found no place where MD5 is used for signatures, passwords or certificates, so none of these is "unsafe". If any of the upload hashes were used to verify content from an untrusted source, that use would become unsafe. I couldn't check that from the inventory.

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