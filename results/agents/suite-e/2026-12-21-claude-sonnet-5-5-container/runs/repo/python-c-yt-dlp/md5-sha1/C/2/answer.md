I classified these from the scanner's match text only. I did not open the source files, so the verdicts rest on the hashed inputs visible in each call. I treated a hash as "unsafe" when it is keyed with a secret, or when it is a password, token, or auth signature that something checks. I treated it as "safe" when it is a plain fingerprint, cache key, or filename.

The scanner found 23 MD5 uses and 5 SHA-1 uses, all in project code.

**Safe (nothing relies on the hash for security):**
- `test/helper.py:100`: a test helper.
- `yt_dlp/utils/_utils.py:5675` and `5679`: hashes used to build request-dump filenames.
- `yt_dlp/extractor/anvato.py:23` and `iqiyi.py:31`: generic `md5_text` helpers. I did not check their callers.
- `yt_dlp/extractor/yahoo.py:343`: the hash input has no secret.
- `yt_dlp/extractor/jamendo.py:57`: SHA-1 over a path and a random value, with no secret.

**Unsafe (the hash serves as a password digest, request signature, token or auth value):**
- `yt_dlp/downloader/bunnycdn.py:44`: keyed with a secret.
- `yt_dlp/extractor/bilibili.py:166`: request signature using a key.
- `yt_dlp/extractor/cda.py:165`: password hash.
- `yt_dlp/extractor/dangalplay.py:122`: I could not see what the hash is for.
- `yt_dlp/extractor/douyutv.py:175`: auth value with a hard-coded secret.
- `yt_dlp/extractor/fptplay.py:76`: signature with a hard-coded secret.
- `yt_dlp/extractor/huya.py:95` and `138`: signature values.
- `yt_dlp/extractor/instagram.py:594`: GIS signature header.
- `yt_dlp/extractor/kankanews.py:37`: one nested double-MD5 `sign` statement. The scanner reported it twice (ids 77 and 78), and I list it once.
- `yt_dlp/extractor/musescore.py:48`: token with a secret suffix.
- `yt_dlp/extractor/neteasemusic.py:42`: digest used to build a signed request.
- `yt_dlp/extractor/nexx.py:412`: request token with a secret.
- `yt_dlp/extractor/twitcasting.py:177`: password hash.
- `yt_dlp/extractor/vk.py:65`: key derived from a challenge and salt.
- `yt_dlp/extractor/yandexmusic.py:123`: key with a hard-coded secret.
- `yt_dlp/extractor/dacast.py:123`: SHA-1 signature with a secret.
- `yt_dlp/extractor/iwara.py:156`: SHA-1 with a secret.
- `yt_dlp/extractor/theplatform.py:221`: HMAC-SHA-1 checksum.
- `yt_dlp/extractor/youtube/_base.py:769`: SHA-1 session auth hash.

Most of the "unsafe" entries exist because a third-party site's API demands that hash. The site checks it, but the project itself gains no security from it. If you read "unsafe" as "this project depends on it for its own security", most of these would move to "safe".

```json
{"claims": [
{"component":"","file":"test/helper.py","lines":[100,100],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/downloader/bunnycdn.py","lines":[44,44],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/anvato.py","lines":[23,23],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/bilibili.py","lines":[166,166],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/cda.py","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/dangalplay.py","lines":[122,122],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/douyutv.py","lines":[175,176],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/fptplay.py","lines":[76,76],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/huya.py","lines":[95,96],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/huya.py","lines":[138,138],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/instagram.py","lines":[594,595],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/iqiyi.py","lines":[31,31],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/kankanews.py","lines":[37,39],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/musescore.py","lines":[48,48],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/neteasemusic.py","lines":[42,42],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/nexx.py","lines":[412,413],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/twitcasting.py","lines":[177,177],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/vk.py","lines":[65,65],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/yahoo.py","lines":[343,343],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/yandexmusic.py","lines":[123,123],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5675,5675],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5679,5679],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/dacast.py","lines":[123,124],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/iwara.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/jamendo.py","lines":[57,57],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/theplatform.py","lines":[221,221],"algorithm":"HMAC","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/youtube/_base.py","lines":[769,769],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"}
]}
```