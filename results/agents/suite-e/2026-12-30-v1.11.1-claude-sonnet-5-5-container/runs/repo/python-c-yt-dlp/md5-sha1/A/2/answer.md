I found 52 uses of MD5 or SHA-1 in the project's Python source. I read the call sites but not the helper functions' callers (for example the `md5_text` and `md5` helpers). Where a hash is only a checksum, a cache key or a filename, I marked it "safe". Where the hash signs a request, authenticates, or protects a secret, I marked it "unsafe".

The calls fall into four groups.

**Safe (non-cryptographic):**
- Test helpers compare MD5 checksums of expected output and downloaded files: `test/helper.py` lines 100 and 227, and `test/test_download.py` line 58.
- `test/test_subtitles.py` has about 30 MD5 comparisons of subtitle text. I listed only the `md5_hash` comparison at line 92 as a claim. The other lines are the same call pattern.
- `yt_dlp/utils/_utils.py` lines 5675 and 5679 build debug-dump filenames.
- `yt_dlp/extractor/yahoo.py` line 343 hashes `space_id` and the host with no secret, to build a request parameter.

**Unsafe (request signing, authentication or secrets):**
- Request signatures and API tokens that include a secret or key:
  - MD5: bunnycdn, anvato, bilibili, dangalplay, douyutv, fptplay, huya, instagram, iqiyi, kankanews, musescore, neteasemusic, nexx, vk, yandexmusic.
  - SHA-1: dacast, iwara, jamendo.
  - HMAC-SHA1: naver, weverse, theplatform.
- Password hashing: `cda.py` and `twitcasting.py` hash the user's password with MD5.
- YouTube's SAPISID-style auth hash uses SHA-1 (`youtube/_base.py` line 769).
- `cookies.py` line 1041 derives the key that decrypts browser cookies with PBKDF2-HMAC-SHA1.
- `wrestleuniverse.py` line 130 uses RSA-OAEP with SHA-1 as its hash.

These are mostly client-side signatures the remote service requires. Even so, the weak hash is what protects the request, so I marked them unsafe. If you'd rather count a signature a third-party server dictates as "not our security", those claims would change to safe.

I left out `set_ciphers('SHA1:...')` in the tests and the `!SHA1` cipher string in `networking/_helper.py`, because they are configuration strings rather than hash calls. I also left out the `SHA1` import in `dependencies/Cryptodome.py`.

```json
{"claims": [
{"component":"","file":"test/helper.py","lines":[100,100],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"test/helper.py","lines":[227,227],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"test/test_download.py","lines":[58,58],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"test/test_subtitles.py","lines":[92,92],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5675,5675],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/utils/_utils.py","lines":[5679,5679],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/extractor/yahoo.py","lines":[343,343],"algorithm":"MD5","what":"hash","verdict":"safe"},
{"component":"","file":"yt_dlp/downloader/bunnycdn.py","lines":[44,44],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/anvato.py","lines":[23,23],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/bilibili.py","lines":[166,166],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/cda.py","lines":[165,165],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/dacast.py","lines":[123,124],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/dangalplay.py","lines":[122,122],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/douyutv.py","lines":[175,176],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/fptplay.py","lines":[76,76],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/huya.py","lines":[95,96],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/huya.py","lines":[138,138],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/instagram.py","lines":[594,595],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/iqiyi.py","lines":[31,31],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/iwara.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/jamendo.py","lines":[57,57],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/kankanews.py","lines":[37,39],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/musescore.py","lines":[48,48],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/naver.py","lines":[121,122],"algorithm":"HMAC","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/neteasemusic.py","lines":[42,42],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/nexx.py","lines":[412,413],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/theplatform.py","lines":[221,221],"algorithm":"HMAC","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/twitcasting.py","lines":[177,177],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/vk.py","lines":[65,65],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/weverse.py","lines":[211,213],"algorithm":"HMAC","what":"mac","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/wrestleuniverse.py","lines":[130,130],"algorithm":"RSA","what":"public-key-encryption","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/yandexmusic.py","lines":[123,123],"algorithm":"MD5","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/extractor/youtube/_base.py","lines":[769,769],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"},
{"component":"","file":"yt_dlp/cookies.py","lines":[1041,1041],"algorithm":"SHA-1","what":"hash","verdict":"unsafe"}
]}
```