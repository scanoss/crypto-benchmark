I classified these from the scanner's inventory (matched code lines and file names) only. I did not open the source files, so the verdicts are judgement calls from the surrounding code in each match.

**Safe (nothing relies on the hash for security):**
- `test/helper.py:100` is a test helper that hashes a string.
- `yt_dlp/utils/_utils.py:5675` and `5679` build dump filenames from the data and basename.
- `yt_dlp/extractor/anvato.py:23` and `yt_dlp/extractor/iqiyi.py:31` are `md5_text` helper functions. I did not trace their callers, so these two are the least certain.
- `yt_dlp/extractor/musescore.py:48` makes a short 4-character token from the video id and a fixed string.
- `yt_dlp/extractor/yahoo.py:343` derives an `ak` parameter from the space id and host.
- `yt_dlp/extractor/jamendo.py:57` builds a request header value from the path and a random value, with no secret.
- `yt_dlp/extractor/dangalplay.py:122` fills an `md5` field in a request.

**Unsafe (a server or protocol relies on the hash as a signature, an authentication token, or password handling):**
- Keyed or secret-salted request signing:
  - `yt_dlp/downloader/bunnycdn.py:44`
  - `yt_dlp/extractor/bilibili.py:166`
  - `yt_dlp/extractor/douyutv.py:175-176`
  - `yt_dlp/extractor/fptplay.py:76`
  - `yt_dlp/extractor/huya.py:95-96` and `138`
  - `yt_dlp/extractor/instagram.py:594-595`
  - `yt_dlp/extractor/kankanews.py:37-39` (the scanner reports this line range twice, so it appears as two claims)
  - `yt_dlp/extractor/neteasemusic.py:42`
  - `yt_dlp/extractor/nexx.py:412-413`
  - `yt_dlp/extractor/vk.py:65`
  - `yt_dlp/extractor/yandexmusic.py:123`
  - `yt_dlp/extractor/dacast.py:123-124` (SHA-1)
  - `yt_dlp/extractor/iwara.py:156` (SHA-1)
  - `yt_dlp/extractor/theplatform.py:221` (HMAC-SHA-1)
- Password hashing:
  - `yt_dlp/extractor/cda.py:165`
  - `yt_dlp/extractor/twitcasting.py:177`
- Authentication hash built from session values: `yt_dlp/extractor/youtube/_base.py:769` (SHA-1). It looks like the `SAPISIDHASH` style header, but I did not read the file to confirm.

Most of these hashes are fixed by the third-party service's protocol, so yt-dlp cannot swap the algorithm. They are still security-relevant, because the remote service uses them to authenticate the request.

```json
{"claims": [
{"component":"","file":"test/helper.py","lines":[100,100],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/downloader/bunnycdn.py","lines":[44,44],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/anvato.py","lines":[23,23],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/bilibili.py","lines":[166,166],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/cda.py","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/dangalplay.py","lines":[122,122],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/douyutv.py","lines":[175,176],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/fptplay.py","lines":[76,76],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/huya.py","lines":[95,96],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/huya.py","lines":[138,138],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/instagram.py","lines":[594,595],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/iqiyi.py","lines":[31,31],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/kankanews.py","lines":[37,39],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/musescore.py","lines":[48,48],"algorithm":"MD5","what":"hash","verdict":"safe"},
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