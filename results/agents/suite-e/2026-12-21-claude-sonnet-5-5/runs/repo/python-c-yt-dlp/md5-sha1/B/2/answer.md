I found 28 uses of MD5 or SHA-1, all in the project's own Python files. This is a judgement call. In most extractors the hash is what a third-party site requires, so the code can't pick a different algorithm. I marked a use "unsafe" when the hash digests a password, a secret or salt, or a session credential. I marked it "safe" when it only builds a filename, a cache key, an ID or a plain request parameter.

Two caveats:
- Most of the extractor findings are marked unreachable by the scanner. I classified them from the matched line alone, because I didn't open the surrounding code.
- I didn't read the callers of `md5_text` in `anvato.py` and `iqiyi.py`. I marked both "safe" from the helper alone, and either could feed a signed request.

**Safe: nothing relies on the hash for security**
- `test/helper.py:100`: MD5 helper in the tests.
- `yt_dlp/utils/_utils.py:5675` and `5679`: MD5 used to build a request-dump filename.
- `yt_dlp/extractor/anvato.py:23` and `iqiyi.py:31`: the `md5_text` helpers.
- `bilibili.py:166`: the `w_rid` request parameter.
- `musescore.py:48`: a 4-character value.
- `instagram.py:594`: the `X-Instagram-GIS` header.
- `huya.py:95` and `138`: stream parameters.
- `neteasemusic.py:42`: a message digest.
- `dangalplay.py:122`: the `md5` field.
- `jamendo.py:57`: the `X-Jam-Call` header, a SHA-1 over a path and a random value.

**Unsafe: the hash covers a password, a secret or a session credential**
- `bunnycdn.py:44`: MD5 over a secret.
- `cda.py:165`: MD5 of the password.
- `twitcasting.py:177`: MD5 of the video password.
- `douyutv.py:175`: MD5 with a hardcoded secret.
- `fptplay.py:76`: MD5 with a hardcoded secret.
- `kankanews.py:37`: double MD5 with a secret, flagged twice (finding ids 77 and 78), so it is one claim.
- `nexx.py:412`: MD5 over a secret.
- `vk.py:65`: MD5 over a challenge and salt.
- `yahoo.py:343`: MD5 over a space ID and host.
- `yandexmusic.py:123`: MD5 with a hardcoded salt.
- `dacast.py:123`: SHA-1 signature with a signing secret.
- `iwara.py:156`: SHA-1 with a secret.
- `theplatform.py:221`: HMAC-SHA-1 signature.
- `youtube/_base.py:769`: SHA-1 `sidhash`, an authorization value.

```json
{"claims": [
{"component":"","file":"test/helper.py","lines":[100,100],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5675,5675],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5679,5679],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/anvato.py","lines":[23,23],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/iqiyi.py","lines":[31,31],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/bilibili.py","lines":[166,166],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/musescore.py","lines":[48,48],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/instagram.py","lines":[594,595],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/huya.py","lines":[95,96],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/huya.py","lines":[138,138],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/neteasemusic.py","lines":[42,42],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/dangalplay.py","lines":[122,122],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/jamendo.py","lines":[57,57],"algorithm":"SHA-1","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/downloader/bunnycdn.py","lines":[44,44],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/cda.py","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/twitcasting.py","lines":[177,177],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/douyutv.py","lines":[175,176],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/fptplay.py","lines":[76,76],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/kankanews.py","lines":[37,39],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/nexx.py","lines":[412,413],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/vk.py","lines":[65,65],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/yahoo.py","lines":[343,343],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/yandexmusic.py","lines":[123,123],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/dacast.py","lines":[123,124],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/iwara.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/theplatform.py","lines":[221,221],"algorithm":"HMAC","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/youtube/_base.py","lines":[769,769],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"}
]}
```