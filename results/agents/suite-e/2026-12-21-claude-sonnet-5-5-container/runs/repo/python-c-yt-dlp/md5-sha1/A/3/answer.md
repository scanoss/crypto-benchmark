MD5 and SHA-1 turn up in about 40 places. The groups below are the ones I could classify. I treated a use as "safe" when the hash only builds a cache key, a filename, a test checksum, or a signature that a third-party site requires. I treated it as "unsafe" when it hashes a password, derives a key, or authenticates a request with a secret.

- **Test code (safe):** `test/helper.py:100` and `test/test_download.py:58` compute MD5 checksums to compare test output.
- **Filename shortening (safe):** `utils/_utils.py:5675` and `:5679` hash data and names into dump filenames.
- **Site-mandated request signatures (safe):** many extractors compute MD5 or SHA-1 values in the format a third-party site demands. These are `bunnycdn`, `anvato`, `bilibili`, `dacast`, `dangalplay`, `douyutv`, `fptplay`, `huya`, `instagram`, `iqiyi`, `iwara`, `jamendo`, `kankanews`, `musescore`, `neteasemusic`, `nexx`, `vk`, `yahoo`, `yandexmusic` and `youtube/_base.py`. Nothing in this project relies on them for security.
- **Password hashing (unsafe):** `cda.py:165` hashes the user's password with MD5. `twitcasting.py:177` does the same.
- **Key derivation (unsafe):** `cookies.py:1041` derives the key that decrypts browser cookies with PBKDF2-HMAC-SHA1.
- **HMAC-SHA1 request authentication (unsafe):** `naver.py`, `weverse.py` and `theplatform.py` authenticate requests with a secret key.

I did not report:
- **Test calls through the wrapper:** the many `md5()` calls in `test_subtitles.py` go through the helper, so only the helper's own call is reported.
- **Cipher-string configuration:** `set_ciphers('SHA1:...')` in `test_networking.py` is a configuration value, not a call that hashes anything.
- **`abc.py:303`:** this is an HMAC call, but I did not check which digest it uses.

```json
{"claims": [
{"component":"","file":"test/helper.py","lines":[100,100],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"test/test_download.py","lines":[58,58],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5675,5675],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5679,5679],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/cookies.py","lines":[1041,1041],"algorithm":"SHA-1","what":"key","verdict":"unsafe"},
{"component":"","file":"yt_dlp/downloader/bunnycdn.py","lines":[44,44],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/anvato.py","lines":[23,23],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/bilibili.py","lines":[166,166],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/cda.py","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/dacast.py","lines":[123,124],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/dangalplay.py","lines":[122,122],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/douyutv.py","lines":[175,176],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/fptplay.py","lines":[76,76],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/huya.py","lines":[95,96],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/huya.py","lines":[138,138],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/instagram.py","lines":[594,595],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/iqiyi.py","lines":[31,31],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/iwara.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/jamendo.py","lines":[57,57],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/kankanews.py","lines":[37,39],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/musescore.py","lines":[48,48],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/naver.py","lines":[121,122],"algorithm":"HMAC-SHA1","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/neteasemusic.py","lines":[42,42],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/nexx.py","lines":[412,413],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/theplatform.py","lines":[221,221],"algorithm":"HMAC-SHA1","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/twitcasting.py","lines":[177,177],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/vk.py","lines":[65,65],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/weverse.py","lines":[211,213],"algorithm":"HMAC-SHA1","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/yahoo.py","lines":[343,343],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/yandexmusic.py","lines":[123,123],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/youtube/_base.py","lines":[769,769],"algorithm":"SHA-1","what":"hash","verdict":"safe"}
]}
```