The repository uses MD5 in 24 places and SHA-1 in 7. Only 5 of the 31 are safe, because nothing relies on the hash for security. I judged this from the call text the inventory shows, and I didn't open the source files.

**Safe (5)**
- `test/helper.py:100` is an MD5 helper lambda used in tests.
- `test/test_download.py:58` is an MD5 checksum of a downloaded test file, used to compare it with an expected value.
- `yt_dlp/utils/_utils.py:5675` and `:5679` use MD5 to build a short, unique filename for request dumps.
- `yt_dlp/extractor/yahoo.py:343` uses MD5 to derive an identifier from a space id and host. It has no secret and doesn't authenticate anything.

**Unsafe (26)**
- **Request signing or tokens:** MD5 or SHA-1 is mixed with a secret or salt to sign a request, build a token or authenticate to a service. A server trusts the result. This covers these MD5 uses:
  - bunnycdn
  - anvato
  - bilibili
  - dangalplay
  - douyutv
  - fptplay
  - both huya calls
  - instagram
  - iqiyi
  - kankanews
  - musescore
  - neteasemusic
  - nexx
  - vk
  - yandexmusic

  It also covers these SHA-1 uses:
  - dacast
  - iwara
  - jamendo
  - the youtube session-id authorization hash
- **HMAC-SHA-1 signatures:** naver, theplatform and weverse use it to sign API requests.
- **Passwords:** cda and twitcasting hash a password with MD5 as part of login or video-password checks.

Some limits on this classification:
- Three of the unsafe uses (douyutv, yandexmusic, dacast) are marked unreachable in the inventory, but the code still relies on the hash for security.
- `kankanews.py` lines 37–39 hold two nested MD5 calls, which the inventory lists as two findings. I report them as one claim.

```json
{"claims": [
{"component":"","file":"test/helper.py","lines":[100,100],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"test/test_download.py","lines":[58,58],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5675,5675],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5679,5679],"algorithm":"MD5","what":"hash","verdict":"safe"},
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
{"component":"","file":"yt_dlp/extractor/musescore.py","lines":[48,48],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/neteasemusic.py","lines":[42,42],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/nexx.py","lines":[412,413],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/twitcasting.py","lines":[177,177],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/vk.py","lines":[65,65],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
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