I didn't open the source files. I classified each use from the scanner's matched line, so some verdicts are judgement calls.

The scanner found 28 uses of MD5 or SHA-1, 23 MD5 and 5 SHA-1. I treated a use as unsafe when the hash is keyed with a secret, hashes a password, or authenticates a request to a remote service. I treated it as safe when it only builds a filename, an identifier or a test helper.

**Safe (nothing relies on the hash for security)**
- `test/helper.py:100`: a test helper that hashes a string.
- `yt_dlp/utils/_utils.py:5675` and `:5679`: these build request-dump filenames.
- `yt_dlp/extractor/yahoo.py:343`: an `ak` identifier derived from public values.
- `yt_dlp/extractor/jamendo.py:57`: an `X-Jam-Call` header built from a path and a random value, with no secret.
- `yt_dlp/extractor/musescore.py:48`: a 4-character token derived from the video id.
- `yt_dlp/extractor/anvato.py:23` and `yt_dlp/extractor/iqiyi.py:31`: generic `md5_text` helpers. I haven't checked their callers, so I marked them safe.
- `yt_dlp/extractor/dangalplay.py:122`: an `md5` field in request data, with no secret visible.

**Unsafe (something relies on the hash)**
- Password hashing: `yt_dlp/extractor/cda.py:165` and `yt_dlp/extractor/twitcasting.py:177`.
- Hashes keyed with an embedded secret or salt, used as request signatures or auth tokens:
  - `yt_dlp/downloader/bunnycdn.py:44`
  - `yt_dlp/extractor/bilibili.py:166`
  - `yt_dlp/extractor/douyutv.py:175-176`
  - `yt_dlp/extractor/fptplay.py:76`
  - `yt_dlp/extractor/huya.py:95-96` and `:138`
  - `yt_dlp/extractor/instagram.py:594-595`
  - `yt_dlp/extractor/kankanews.py:37-39`, where the scanner reports two findings (ids 77 and 78) on the same lines, so I made one claim.
  - `yt_dlp/extractor/neteasemusic.py:42`
  - `yt_dlp/extractor/nexx.py:412-413`
  - `yt_dlp/extractor/vk.py:65`
  - `yt_dlp/extractor/yandexmusic.py:123`
  - `yt_dlp/extractor/dacast.py:123-124` (SHA-1)
  - `yt_dlp/extractor/iwara.py:156` (SHA-1)
  - `yt_dlp/extractor/youtube/_base.py:769` (SHA-1, the `sidhash` auth value)
- `yt_dlp/extractor/theplatform.py:221`: HMAC-SHA-1 request signing.

Even the unsafe uses are protocol-compatibility code. The hash is required by a third-party server, and yt-dlp doesn't pick it for its own security.

```json
{"claims": [
{"component":"","file":"test/helper.py","lines":[100,100],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5675,5675],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5679,5679],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/yahoo.py","lines":[343,343],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/jamendo.py","lines":[57,57],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/musescore.py","lines":[48,48],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/anvato.py","lines":[23,23],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/iqiyi.py","lines":[31,31],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/dangalplay.py","lines":[122,122],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/cda.py","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/twitcasting.py","lines":[177,177],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/downloader/bunnycdn.py","lines":[44,44],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/bilibili.py","lines":[166,166],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/douyutv.py","lines":[175,176],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/fptplay.py","lines":[76,76],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/huya.py","lines":[95,96],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/huya.py","lines":[138,138],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/instagram.py","lines":[594,595],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/kankanews.py","lines":[37,39],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/neteasemusic.py","lines":[42,42],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/nexx.py","lines":[412,413],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/vk.py","lines":[65,65],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/yandexmusic.py","lines":[123,123],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/dacast.py","lines":[123,124],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/iwara.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/theplatform.py","lines":[221,221],"algorithm":"HMAC","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/youtube/_base.py","lines":[769,769],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"}
]}
```