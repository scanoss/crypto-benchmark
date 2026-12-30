This repository uses MD5 in 24 places and SHA-1 in 7. I judged each from the call's code snippet in the inventory, and I didn't open the surrounding files. Four uses are safe and the rest are unsafe.

**Safe (nothing relies on the hash for security):**
- `test/helper.py:100` is an MD5 helper lambda in the test code.
- `test/test_download.py:58` computes the MD5 of a downloaded file in a test, as a checksum comparison.
- `yt_dlp/utils/_utils.py:5675` and `:5679` build a filename for a request dump. The hash only makes a name.

**Unsafe (a request signature, token, auth header or password hash depends on it):**
- **MD5:**
  - `bunnycdn.py`: ping token built from a secret.
  - `anvato.py`: `md5_text` helper.
  - `bilibili.py`: `w_rid` signature.
  - `cda.py`: password hash.
  - `dangalplay.py`: API data hash.
  - `douyutv.py`: `auth` parameter. The scanner marks this one unreachable.
  - `fptplay.py`: token.
  - `huya.py`: two uses, the `wsSecret` and the inner `ss` hash.
  - `instagram.py`: `X-Instagram-GIS` header.
  - `iqiyi.py`: `md5_text` helper.
  - `kankanews.py`: nested MD5 `sign` parameter. The scanner lists it as two findings, but it is one call site.
  - `musescore.py`: auth token.
  - `neteasemusic.py`: message digest for the EAPI request.
  - `nexx.py`: request token.
  - `twitcasting.py`: password hash.
  - `vk.py`: key hash.
  - `yahoo.py`: `ak` parameter.
  - `yandexmusic.py`: key. The scanner marks this one unreachable.
- **SHA-1:**
  - `dacast.py`: signature. The scanner marks this one unreachable.
  - `iwara.py`: `x_version` header.
  - `jamendo.py`: `X-Jam-Call` header.
  - `youtube/_base.py`: SID authorization hash.
- **HMAC-SHA-1:**
  - `naver.py`: request signature.
  - `theplatform.py`: URL signing.
  - `weverse.py`: request signature.

The unsafe verdicts mean the code uses MD5 or SHA-1 as a signature, token or password hash. They don't mean an attacker can break each one. In most of them the remote service sets the scheme, so the project can't switch to a stronger hash by itself. HMAC-SHA-1 is also much less exposed to collision attacks than plain SHA-1.

```json
{"claims": [
{"component":"","file":"test/helper.py","lines":[100,100],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"test/test_download.py","lines":[58,58],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5675,5675],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5679,5679],"algorithm":"MD5","what":"hash","verdict":"safe"},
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
{"component":"","file":"yt_dlp/extractor/musescore.py","lines":[48,48],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/neteasemusic.py","lines":[42,42],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/nexx.py","lines":[412,413],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/twitcasting.py","lines":[177,177],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/vk.py","lines":[65,65],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/yahoo.py","lines":[343,343],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/yandexmusic.py","lines":[123,123],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/dacast.py","lines":[123,124],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/iwara.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/jamendo.py","lines":[57,57],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/naver.py","lines":[121,122],"algorithm":"HMAC-SHA-1","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/theplatform.py","lines":[221,221],"algorithm":"HMAC-SHA-1","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/weverse.py","lines":[211,213],"algorithm":"HMAC-SHA-1","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/youtube/_base.py","lines":[769,769],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"}
]}
```