Most uses in this repository are unsafe. The extractors hash a secret, a password or a session value to authenticate to a remote service. The only safe ones are the test helpers, the request-dump filenames and two non-secret identifiers.

I classified from the scanner's matched lines and call chains. I did not open the source files, so the judgments on the ambiguous cases (Dangalplay, Anvato, Iqiyi, Jamendo, Yahoo) are inferred from names and arguments.

**MD5, safe** (nothing relies on the hash for security):
- `test/helper.py:100` is a test helper that hashes a string.
- `test/test_download.py:58` computes a file checksum in a test.
- `yt_dlp/utils/_utils.py:5675` and `:5679` build request-dump filenames.
- `yt_dlp/extractor/yahoo.py:343` hashes a space id and host into an identifier. No secret is involved.

**MD5, unsafe** (the hash is part of a signature, token or credential check):
- `yt_dlp/downloader/bunnycdn.py:44` hashes a secret into a ping token.
- `yt_dlp/extractor/anvato.py:23` is an MD5 text helper used to sign API requests.
- `yt_dlp/extractor/bilibili.py:166` computes the `w_rid` request signature.
- `yt_dlp/extractor/cda.py:165` hashes the login password.
- `yt_dlp/extractor/dangalplay.py:122` builds API request data.
- `yt_dlp/extractor/douyutv.py:175-176` computes an auth value with an embedded secret. The scanner marks it unreachable.
- `yt_dlp/extractor/fptplay.py:76` hashes a request with a hard-coded secret.
- `yt_dlp/extractor/huya.py:95-96` and `:138` compute the `wsSecret` and an intermediate hash for it.
- `yt_dlp/extractor/instagram.py:594-595` computes the `X-Instagram-GIS` request signature.
- `yt_dlp/extractor/iqiyi.py:31` is an MD5 text helper used for request signing.
- `yt_dlp/extractor/kankanews.py:37-39` computes a double-MD5 request signature. The scanner reports this call twice (ids 105 and 106), and I list it once.
- `yt_dlp/extractor/musescore.py:48` generates an auth token.
- `yt_dlp/extractor/neteasemusic.py:42` computes the digest for an encrypted API request.
- `yt_dlp/extractor/nexx.py:412-413` computes a request token from a secret.
- `yt_dlp/extractor/twitcasting.py:177` hashes the video password.
- `yt_dlp/extractor/vk.py:65` computes a key hash from a challenge and salt.
- `yt_dlp/extractor/yandexmusic.py:123` hashes a secret and path into a key. The scanner marks it unreachable.

**SHA-1, safe:**
- `yt_dlp/extractor/jamendo.py:57` hashes a path and a random value into the `X-Jam-Call` header. No secret is involved.

**SHA-1 and HMAC-SHA-1, unsafe:**
- `yt_dlp/extractor/dacast.py:123-124` signs a request with a secret. The scanner marks it unreachable.
- `yt_dlp/extractor/iwara.py:156` hashes a secret into an `x_version` header value.
- `yt_dlp/extractor/naver.py:121-122` is an HMAC-SHA-1 request signature.
- `yt_dlp/extractor/theplatform.py:221` is an HMAC-SHA-1 URL signature.
- `yt_dlp/extractor/weverse.py:211-213` is an HMAC-SHA-1 request signature.
- `yt_dlp/extractor/youtube/_base.py:769` computes the SAPISIDHASH-style authorization value from cookies.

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
{"component":"","file":"yt_dlp/extractor/naver.py","lines":[121,122],"algorithm":"HMAC-SHA-1","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/theplatform.py","lines":[221,221],"algorithm":"HMAC-SHA-1","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/weverse.py","lines":[211,213],"algorithm":"HMAC-SHA-1","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/youtube/_base.py","lines":[769,769],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"}
]}
```