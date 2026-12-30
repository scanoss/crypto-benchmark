MD5 or SHA-1 is called in 40 places. I read the code around about 20 of them and classified the rest from the grep line alone. I did not re-read the 2 `hashlib` calls in `yt_dlp/utils/_utils.py` after the grep. "Unsafe" here means something authenticates or protects data with the hash. "Safe" means it is only a checksum, an identifier or a filename.

**Safe (nothing relies on the hash for security):**
- `test/helper.py:100` and `test/test_download.py:58` use MD5 to compare test output and downloaded files with expected checksums.
- `yt_dlp/utils/_utils.py:5675` and `:5679` use MD5 to build shortened, unique debug-dump filenames.
- `yt_dlp/extractor/anvato.py:23` and `iqiyi.py:31` are plain unkeyed `md5_text` helpers. I did not trace their callers, so I'm classing them as safe from the helper alone.
- `yahoo.py:343` and `huya.py:138` are unkeyed digests, an ID parameter and an intermediate value. I did not trace what the Yahoo server does with its parameter.

**Unsafe (the hash authenticates a request, derives a key or hashes a password):**
- **Request signatures and tokens:** these MD5/SHA-1 values are sent to the server as signatures or tokens. Many mix in an embedded secret. They are in `bunnycdn`, `nexx`, `kankanews`, `douyutv`, `bilibili`, `yandexmusic`, `musescore`, `vk`, `fptplay`, `iwara`, `jamendo`, `dacast`, `instagram`, `neteasemusic`, `dangalplay` and `huya:95`. I classed a hash as unsafe whenever the server could use it as a credential.
- **HMAC-SHA1 request signing:** `theplatform.py:221`, `naver.py:121`, `weverse.py:211`.
- **YouTube auth header:** `youtube/_base.py:769` is a SHA-1 auth hash.
- **Password hashes:** `twitcasting.py:177` and `cda.py:162` hash the video password with MD5.
- **Cookie key derivation:** `cookies.py:1041` uses PBKDF2-HMAC-SHA1 to derive the key that decrypts browser cookies.

The line ranges for `weverse` and `huya:95` are approximate.

```json
{"claims": [
{"component":"","file":"test/helper.py","lines":[100,100],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"test/test_download.py","lines":[58,58],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5675,5675],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5679,5679],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/anvato.py","lines":[23,23],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/iqiyi.py","lines":[31,31],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/yahoo.py","lines":[343,343],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/huya.py","lines":[138,138],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/huya.py","lines":[95,96],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/downloader/bunnycdn.py","lines":[44,44],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/cookies.py","lines":[1041,1041],"algorithm":"SHA-1","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/nexx.py","lines":[412,413],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/youtube/_base.py","lines":[769,769],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/jamendo.py","lines":[57,57],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/twitcasting.py","lines":[177,177],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/douyutv.py","lines":[175,176],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/kankanews.py","lines":[37,39],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/dacast.py","lines":[123,124],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/neteasemusic.py","lines":[42,42],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/instagram.py","lines":[594,595],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/musescore.py","lines":[48,48],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/theplatform.py","lines":[221,221],"algorithm":"HMAC","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/dangalplay.py","lines":[122,122],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/yandexmusic.py","lines":[123,123],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/naver.py","lines":[121,122],"algorithm":"HMAC","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/cda.py","lines":[162,166],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/bilibili.py","lines":[166,166],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/weverse.py","lines":[211,213],"algorithm":"HMAC","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/iwara.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/vk.py","lines":[65,65],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/fptplay.py","lines":[76,76],"algorithm":"MD5","what":"hash","verdict":"unsafe"}
]}
```