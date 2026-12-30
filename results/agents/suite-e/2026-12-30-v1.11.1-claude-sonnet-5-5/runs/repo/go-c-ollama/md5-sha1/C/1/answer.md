I found MD5 in six places and no SHA-1. All six are non-security uses, so every verdict is "safe". I read the code at each site, and the inventory shows no SHA-1 findings.

- **`app/wintray/tray.go:436`**: `md5.Sum(iconBytes)` makes a cache filename for a temporary tray icon. It only names a file, so nothing relies on it for security.
- **`server/upload.go:185` and `:230`**: MD5 builds the S3-style multipart ETag (`md5-of-part-md5s-N`) sent to the registry on upload commit. It is a protocol checksum for transfer integrity, and the blob's real integrity check is its separate `Digest`. A forged ETag would gain an attacker nothing here.
- **`transfer/upload.go:565`, `:634` and `:731`**: these compute the same per-part and composite ETag for the multipart upload. The hash is fed from the bytes actually sent, so it works as a storage-compatibility checksum, not as authentication.

The inventory marks the upload sites as unreachable and the tray site as reachable. That doesn't change the verdicts.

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