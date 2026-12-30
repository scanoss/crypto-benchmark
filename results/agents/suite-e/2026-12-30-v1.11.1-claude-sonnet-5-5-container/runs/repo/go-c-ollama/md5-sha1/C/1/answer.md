I found MD5 in six places and no SHA-1 anywhere. I judged all six safe. In each one the hash is a filename key or an S3-style ETag checksum, and nothing relies on it for security.

- **`app/wintray/tray.go:436`**: MD5 of the icon bytes names a temp file (`ollama_temp_icon_<hash>`). It is only a cache key, so it is safe.
- **`server/upload.go:185`**: MD5 of the per-part sums builds the composite multipart ETag for the commit request. It is an S3-style ETag, not an integrity guarantee. The blob's real integrity check is the separate `digest` value, so this is safe.
- **`server/upload.go:230`**: MD5 of each uploaded part's bytes, fed in through a `TeeReader`, feeds the same ETag. It is safe.
- **`transfer/upload.go:565`**: MD5 composite of the part hashes forms the final ETag PUT. It is safe.
- **`transfer/upload.go:634`** and **`transfer/upload.go:731`**: per-part MD5 hashes fed inline during upload feed that composite ETag. Both are safe.

The inventory marks every `server/upload.go` and `transfer/upload.go` finding unreachable. Only the tray use is reachable.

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