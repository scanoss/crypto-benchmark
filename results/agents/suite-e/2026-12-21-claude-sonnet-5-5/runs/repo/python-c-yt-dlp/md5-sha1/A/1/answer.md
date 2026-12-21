Every MD5 or SHA-1 call I found is below. I read the code around `yt_dlp/utils/_utils.py`, `tiktok.py` and `huya.py`. The other verdicts come from the grep hit lines and file names, so some are judgement calls. I read a call as unsafe when a remote server or a secret depends on the digest for request signing, authentication or key derivation. I read it as safe when the digest only names a file, checks test data or acts as an identifier.

**Safe (non-cryptographic use):**
- `test/helper.py:100`: the `md5` helper that the tests use to compare expected output.
- `test/test_download.py:58`: MD5 file checksum used in test assertions.
- `yt_dlp/utils/_utils.py:5675` and `5679`: MD5 used only to build shortened debug-dump filenames.

**Unsafe (something relies on the hash for security):**
- `yt_dlp/cookies.py:1041`: PBKDF2-HMAC-SHA1 key derivation for browser cookie decryption.
- `yt_dlp/extractor/youtube/_base.py:769`: SHA-1 for the SAPISIDHASH authorization hash.
- `yt_dlp/extractor/dacast.py:123`: SHA-1 signing value in the request.
- `yt_dlp/extractor/iwara.py:156`: SHA-1 with an embedded secret, used as an `X-Version` header.
- `yt_dlp/extractor/jamendo.py:57`: SHA-1 used as the `X-Jam-Call` token.
- `yt_dlp/extractor/naver.py:122`: HMAC-SHA1 request signature.
- `yt_dlp/extractor/weverse.py:213`: HMAC-SHA1 request signature.
- `yt_dlp/extractor/theplatform.py:221`: HMAC-SHA1 request signature.
- `yt_dlp/downloader/bunnycdn.py:44`: MD5 over a secret and request context.
- `yt_dlp/extractor/anvato.py:23`: MD5 helper used for signing.
- `yt_dlp/extractor/bilibili.py:166`: MD5 request signature (`w_rid`).
- `yt_dlp/extractor/cda.py:165`: MD5 of the password, used in login.
- `yt_dlp/extractor/dangalplay.py:122`: MD5 request signing.
- `yt_dlp/extractor/douyutv.py:175`: MD5 request auth with an embedded secret.
- `yt_dlp/extractor/fptplay.py:76`: MD5 token with an embedded secret.
- `yt_dlp/extractor/huya.py:95` and `138`: MD5 request signing (`wsSecret`) and signing digest. The call at line 138 passes a `str` to `hashlib.md5`, which would fail at runtime. It is still a signing use.
- `yt_dlp/extractor/instagram.py:594`: MD5 for the `X-Instagram-GIS` signature.
- `yt_dlp/extractor/iqiyi.py:31`: MD5 helper used for request signing.
- `yt_dlp/extractor/kankanews.py:37`: double MD5 request signature.
- `yt_dlp/extractor/musescore.py:48`: MD5 authentication token.
- `yt_dlp/extractor/neteasemusic.py:42`: MD5 request signing.
- `yt_dlp/extractor/nexx.py:412`: MD5 request token from the domain secret.
- `yt_dlp/extractor/twitcasting.py:177`: MD5 of the video password.
- `yt_dlp/extractor/vk.py:65`: MD5 challenge key.
- `yt_dlp/extractor/yahoo.py:343`: MD5 `ak` request parameter.
- `yt_dlp/extractor/yandexmusic.py:123`: MD5 signed download-URL key.

```json
{"claims": [
{"component":"","file":"test/helper.py","lines":[100,100],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"test/test_download.py","lines":[58,58],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5675,5675],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5679,5679],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/cookies.py","lines":[1041,1041],"algorithm":"SHA-1","what":"other","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/youtube/_base.py","lines":[769,769],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/dacast.py","lines":[123,124],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/iwara.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/jamendo.py","lines":[57,57],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/naver.py","lines":[121,122],"algorithm":"HMAC","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/weverse.py","lines":[211,213],"algorithm":"HMAC","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/theplatform.py","lines":[221,221],"algorithm":"HMAC","what":"mac","verdict":"unsafe"},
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
{"component":"","file":"yt_dlp/extractor/yandexmusic.py","lines":[123,123],"algorithm":"MD5","what":"hash","verdict":"unsafe"}
]}
```