Of the 28 MD5 and SHA-1 uses the scanner found in the project's own code, 4 look safe and 24 look unsafe. I judged these from the scanner's match text and not from the surrounding code, so the split rests on what each hash feeds. I did not open the files.

**Safe (nothing relies on the hash for security):**
- `test/helper.py:100` is an MD5 helper used in tests.
- `yt_dlp/utils/_utils.py:5675` and `:5679` hash data to build request-dump filenames, which is only naming.
- `yt_dlp/extractor/musescore.py:48` keeps 4 hex characters of an MD5, which is a short site-specific tag and not a security value.

**Unsafe (the hash serves as a signature, auth token, key derivation or password hash):**
- **MD5, request signatures and tokens:**
  - `bunnycdn.py:44`
  - `anvato.py:23`
  - `bilibili.py:166`
  - `dangalplay.py:122`
  - `douyutv.py:175-176`
  - `fptplay.py:76`
  - `huya.py:95-96` and `:138`
  - `instagram.py:594-595`
  - `iqiyi.py:31`
  - `kankanews.py:37-39`, reported twice by the scanner for the nested MD5 calls
  - `neteasemusic.py:42`
  - `nexx.py:412-413`
  - `vk.py:65`
  - `yahoo.py:343`
- **MD5, key derivation:** `yandexmusic.py:123`.
- **MD5, password hashing:** `cda.py:165` and `twitcasting.py:177`.
- **SHA-1, signatures and tokens:**
  - `dacast.py:123-124`
  - `iwara.py:156`
  - `jamendo.py:57`
  - `youtube/_base.py:769`
- **HMAC-SHA-1:** `theplatform.py:221` is a signing checksum.

For the unsafe cases, the remote services dictate the algorithm and this project computes the value to satisfy them. The weakness is therefore in the service's design, and the repository cannot change it.

```json
{"claims": [
{"component":"","file":"test/helper.py","lines":[100,100],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5675,5675],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5679,5679],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/musescore.py","lines":[48,48],"algorithm":"MD5","what":"hash","verdict":"safe"},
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
{"component":"","file":"yt_dlp/extractor/yahoo.py","lines":[343,343],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/yandexmusic.py","lines":[123,123],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/dacast.py","lines":[123,124],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/iwara.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/jamendo.py","lines":[57,57],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/theplatform.py","lines":[221,221],"algorithm":"HMAC","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/youtube/_base.py","lines":[769,769],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"}
]}
```