The inventory shows 28 uses of MD5 or SHA-1 in the project's own Python files. I judged each from the matched line the inventory gives. I did not open the surrounding code, so the call-site judgements are less certain than the line numbers.

**Safe (nothing relies on the hash for security):**
- `test/helper.py:100` is a test helper that hashes a string.
- `yt_dlp/utils/_utils.py:5675` and `:5679` build a filename for request dumps. The hash is only used to name a file.
- `yt_dlp/extractor/musescore.py:48` computes a 4-character checksum with no secret in it.
- `yt_dlp/extractor/yahoo.py:343` builds an `ak` parameter from public values.

**Unsafe (a server or protocol relies on the hash for authentication, signing or password handling):**
- **Request signing or tokens using a secret or salt, MD5:**
  - `bunnycdn.py:44`
  - `douyutv.py:175-176`
  - `fptplay.py:76`
  - `kankanews.py:37-39`, reported once. The inventory lists it twice, as findings 77 and 78, for the same lines.
  - `nexx.py:412-413`
  - `vk.py:65`
  - `yandexmusic.py:123`
  - `huya.py:95-96` and `:138`
  - `bilibili.py:166`
  - `instagram.py:594-595`
  - `dangalplay.py:122`
  - `neteasemusic.py:42`
- **Request signing or tokens using a secret or salt, SHA-1 or HMAC-SHA-1:**
  - `dacast.py:123-124`
  - `iwara.py:156`
  - `jamendo.py:57`
  - `theplatform.py:221` (HMAC-SHA-1)
  - `youtube/_base.py:769`
- **Password hashing:**
  - `cda.py:165`
  - `twitcasting.py:177`
- **Hash helpers (`md5_text`) in extractors, likely used for request signing:**
  - `anvato.py:23`
  - `iqiyi.py:31`

I called these unsafe because the remote service checks the hash for authentication. The scanner marks most of them unreachable from the application's entry points, so they are mainly latent. The project cannot change them, because the third-party services dictate MD5 or SHA-1. For a post-quantum migration they are low priority. Neither hash is a post-quantum concern, but both are weak against classical attacks.

```json
{"claims": [
{"component":"","file":"test/helper.py","lines":[100,100],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5675,5675],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5679,5679],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/musescore.py","lines":[48,48],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/yahoo.py","lines":[343,343],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/downloader/bunnycdn.py","lines":[44,44],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/anvato.py","lines":[23,23],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/bilibili.py","lines":[166,166],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/cda.py","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/dangalplay.py","lines":[122,122],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/douyutv.py","lines":[175,176],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/fptplay.py","lines":[76,76],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/huya.py","lines":[95,96],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/huya.py","lines":[138,138],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/instagram.py","lines":[594,595],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/iqiyi.py","lines":[31,31],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/kankanews.py","lines":[37,39],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/neteasemusic.py","lines":[42,42],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/nexx.py","lines":[412,413],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/twitcasting.py","lines":[177,177],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/vk.py","lines":[65,65],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/yandexmusic.py","lines":[123,123],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/dacast.py","lines":[123,124],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/iwara.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/jamendo.py","lines":[57,57],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/theplatform.py","lines":[221,221],"algorithm":"HMAC","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/youtube/_base.py","lines":[769,769],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"}
]}
```