I found 24 MD5 uses and 7 SHA-1 uses, all in project code, and I counted each call once. I split them on whether the hash stands in for a secret or credential. I judged that from the matched lines in the inventory, and I did not read the surrounding code. The hash is cryptographic, and so I call it unsafe, when it signs requests with a secret, hashes a password, or builds an auth token. Test checksums and file names don't depend on the hash for security.

**Safe (nothing relies on the hash for security)**
- `test/helper.py:100` and `test/test_download.py:58`: MD5 of test data and downloaded files as a checksum.
- `yt_dlp/utils/_utils.py:5675` and `:5679`: MD5 used to build request-dump file names.
- `yt_dlp/extractor/yahoo.py:343`: MD5 of a space id and host, with no secret involved.
- `yt_dlp/extractor/jamendo.py:57`: SHA-1 of a path and a random value, sent as a request header, with no secret involved.

**Unsafe (the hash acts as a signature, token or password hash)**
- MD5 mixed with a hard-coded or session secret:
  - `bunnycdn.py:44`
  - `bilibili.py:166`
  - `douyutv.py:175-176`
  - `fptplay.py:76`
  - `huya.py:95-96` and `:138`
  - `kankanews.py:37-39` (double MD5)
  - `musescore.py:48`
  - `neteasemusic.py:42`
  - `nexx.py:412-413`
  - `vk.py:65`
  - `yandexmusic.py:123`
  - `instagram.py:594-595`
- MD5 used as a request signature or API data:
  - `anvato.py:23`
  - `iqiyi.py:31`
  - `dangalplay.py:122`
- MD5 of a password:
  - `cda.py:165`
  - `twitcasting.py:177`
- SHA-1 with a secret or for authorization:
  - `dacast.py:123-124`
  - `iwara.py:156`
  - `youtube/_base.py:769` (SAPISID-style authorization header)
- HMAC-SHA-1 request signing:
  - `naver.py:121-122`
  - `theplatform.py:221`
  - `weverse.py:211-213`

```json
{"claims": [
{"component":"","file":"test/helper.py","lines":[100,100],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"test/test_download.py","lines":[58,58],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5675,5675],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5679,5679],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/yahoo.py","lines":[343,343],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/jamendo.py","lines":[57,57],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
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
{"component":"","file":"yt_dlp/extractor/youtube/_base.py","lines":[769,769],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/naver.py","lines":[121,122],"algorithm":"HMAC-SHA-1","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/theplatform.py","lines":[221,221],"algorithm":"HMAC-SHA-1","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/weverse.py","lines":[211,213],"algorithm":"HMAC-SHA-1","what":"mac","verdict":"unsafe"}
]}
```