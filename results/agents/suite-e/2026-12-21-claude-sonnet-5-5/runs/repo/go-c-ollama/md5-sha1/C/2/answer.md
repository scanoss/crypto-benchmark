MD5 is used in six places, and SHA-1 isn't used anywhere. The inventory found no SHA-1 findings. I read each MD5 call site, and none of them relies on the hash for security.

- **`app/wintray/tray.go:436`:** `md5.Sum(iconBytes)` builds a temp-file name for the tray icon (`ollama_temp_icon_<hash>`). It's only a cache key, so it's safe.
- **`server/upload.go:185`:** this builds the S3-style multipart ETag, which is the MD5 of the part MD5s. It goes into the `etag` query parameter when the upload is committed. It's a transfer checksum, and the blob's real digest is the separate `digest` parameter. It's safe.
- **`server/upload.go:230`:** this hashes each uploaded part as it streams out, to feed that same ETag. It's safe.
- **`transfer/upload.go:565`:** this is the composite multipart ETag again, sent in the `etag` query parameter. It's safe.
- **`transfer/upload.go:634`:** this is the per-part MD5 of the PATCH body, used for the composite ETag. It's safe.
- **`transfer/upload.go:731`:** this is the per-part MD5 of the CDN PUT body, used for the composite ETag. It's safe.

I only read the code around these six call sites, not the whole repository. I'm relying on the inventory for the claim that nothing else uses MD5 or SHA-1.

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