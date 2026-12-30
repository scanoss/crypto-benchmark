MD5 is used in six places and SHA-1 in none (the inventory has no SHA-1 findings). I judge all six safe, because nothing relies on MD5 to resist an attacker.

**`app/wintray/tray.go:436`: safe.** `md5.Sum(iconBytes)` builds a temp filename, `ollama_temp_icon_<hash>`, so the same icon is written only once. It's a cache key and no security decision depends on it.

**`server/upload.go:185` and `:230`: safe.** These build the multipart-upload ETag. Line 230 hashes each part as it streams, and line 185 combines the part hashes into the composite sent as `etag=<md5>-<nparts>` when the upload is committed. This is the S3-style ETag the registry expects. The blob's real identity check is the separate SHA-256 `digest`.

**`transfer/upload.go:565`, `:634` and `:731`: safe.** This is the same ETag scheme in the newer transfer path. Lines 634 and 731 hash each part, on the PATCH and on the CDN PUT respectively. Line 565 combines them into the composite ETag. It's again a protocol-compatibility checksum, with the SHA-256 digest sent alongside it.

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