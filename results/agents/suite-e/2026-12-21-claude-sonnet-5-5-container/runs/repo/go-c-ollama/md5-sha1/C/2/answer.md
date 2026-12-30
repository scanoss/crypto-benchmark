The inventory shows six MD5 uses in the project and no SHA-1 uses. I read the code around each call. In every case the hash is not used for security, so all six are "safe".

- **`app/wintray/tray.go:436`:** `md5.Sum` hashes the icon bytes to build a temp file name (`ollama_temp_icon_<hash>`). It is only a cache key, so it is safe.
- **`server/upload.go:185`:** `md5.New()` builds the multipart ETag, which is the MD5 of the part sums plus the part count. It is sent in the commit request as an S3-style ETag. It is a protocol checksum and is safe. The blob's integrity digest is passed separately as `digest`.
- **`server/upload.go:230`:** `md5.New()` is a per-part checksum. It is fed through a `TeeReader` while the part uploads. It is an integrity checksum for the transfer and is safe.
- **`transfer/upload.go:565`:** `md5.New()` builds the composite ETag over the part hashes for the chunked upload. It is the same S3-style ETag pattern and is safe.
- **`transfer/upload.go:634`:** `md5.New()` is a per-part hash computed while the part uploads. It is only a transfer checksum and is safe.
- **`transfer/upload.go:731`:** `md5.New()` is a per-part hash for the CDN PUT. It is only a transfer checksum and is safe.

Two other files matched my text search for "md5": `server/gguf_metadata_test.go` and `integration/audio_test_data_test.go`. Neither is a hash call. The first has the string `"md5:"` as a test input for a bad digest. The second is embedded base64 data.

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