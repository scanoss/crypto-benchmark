The repository calls MD5 in five places and SHA-1 in none. I found them with a text search for the `crypto/md5` and `crypto/sha1` imports and their calls. I then read the code around each call. I judged all five safe, because none of them uses the hash to protect anything against an attacker.

- **`app/wintray/tray.go:436`:** this hashes the icon bytes to build a temporary file name, `ollama_temp_icon_<hash>`. It is only a cache key, so it is safe.
- **`server/upload.go:185`:** this builds an MD5 over the per-part sums and adds it to the blob upload commit request. It is a transfer checksum for the multipart upload, not an authentication step, so it is safe.
- **`server/upload.go:230`:** this hashes each uploaded part as it streams through, using the same checksum scheme. It is safe.
- **`transfer/upload.go:565`:** this is the composite MD5 over the part hashes, built in the same way as the one in `server/upload.go`. It is safe.
- **`transfer/upload.go:634` and `transfer/upload.go:731`:** these are the per-part MD5s computed while the PATCH and PUT bodies stream out. They are safe.

These upload checksums are a judgement call. They may be checked against what the registry returns, and I did not trace that check. They still look like integrity checks against corruption, not a defence against tampering, which is why I marked them safe. The calls in `server/upload.go` and `transfer/upload.go` are the ones to look at again if you disagree.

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