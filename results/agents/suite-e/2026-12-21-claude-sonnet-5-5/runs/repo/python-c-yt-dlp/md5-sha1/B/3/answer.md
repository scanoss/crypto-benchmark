The scanner found 23 MD5 uses and 5 SHA-1 uses, all in the project's own Python code. I judged each one from the matched source line alone, without opening the surrounding files. So the safe/unsafe verdicts are my reading of what each line suggests, not something I confirmed from the call sites.

**Verdict rule I used**
- **Safe:** the hash is a filename, a test helper, or a request-parameter value with no secret or credential in it.
- **Unsafe:** the hash is mixed with a secret, password or key and used as a signature, token or authentication value.

Most of these hashes are the client reproducing a signature that a third-party site's API expects. I still marked the ones that contain secrets or passwords as unsafe, because the hash is acting as an authenticator.

**Safe**
- `test/helper.py:100`: an MD5 helper in the tests.
- `yt_dlp/utils/_utils.py:5675` and `5679`: MD5 used to build request-dump filenames.
- `yt_dlp/extractor/musescore.py:48`: MD5 truncated to 4 characters, used as a short tag.
- `yt_dlp/extractor/anvato.py:23`, `iqiyi.py:31` and `jamendo.py:57`: plain digests with no secret visible on the line. For `jamendo.py:57` the input is a path plus a random value.
- `yt_dlp/extractor/instagram.py:594`: MD5 over request variables, used as a header value.
- `yt_dlp/extractor/bilibili.py:166`: MD5 used as a request-parameter signature. The key it includes is fetched from the site, not a secret I can see.
- `yt_dlp/extractor/huya.py:95` and `138`: MD5 over request parameters, used as stream URL parameters.

**Unsafe**
- `yt_dlp/downloader/bunnycdn.py:44`: MD5 over a secret plus request fields, as an authentication value.
- `yt_dlp/extractor/cda.py:165`: MD5 of the user's password.
- `yt_dlp/extractor/twitcasting.py:177`: MD5 of a video password.
- `yt_dlp/extractor/dangalplay.py:122`: MD5 of an `unhashed` string, used as an `md5` field.
- `yt_dlp/extractor/douyutv.py:175`: MD5 over request data plus a hardcoded secret.
- `yt_dlp/extractor/fptplay.py:76`: MD5 with a hardcoded secret prefix.
- `yt_dlp/extractor/kankanews.py:37`: double MD5 with a hardcoded secret, used as a request signature. The scanner reported this call twice (findings 77 and 78), so I report it once.
- `yt_dlp/extractor/neteasemusic.py:42`: MD5 digest of a message, part of request signing.
- `yt_dlp/extractor/nexx.py:412`: MD5 over a secret, used as a request token.
- `yt_dlp/extractor/vk.py:65`: MD5 over a challenge hash and salt.
- `yt_dlp/extractor/yahoo.py:343`: MD5 used as an `ak` request key.
- `yt_dlp/extractor/yandexmusic.py:123`: MD5 with a hardcoded secret, used as a download key.
- `yt_dlp/extractor/dacast.py:123`: SHA-1 over a signing secret, used as a signature.
- `yt_dlp/extractor/iwara.py:156`: SHA-1 with a hardcoded secret.
- `yt_dlp/extractor/theplatform.py:221`: HMAC-SHA-1 signature.
- `yt_dlp/extractor/youtube/_base.py:769`: SHA-1 `sidhash`, used for authentication.

The scanner marked many of these as unreachable. I classified them by how the hash is used, not by reachability.

```json
{"claims": [
{"component": "", "file": "test/helper.py", "lines": [100, 100], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [5675, 5675], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [5679, 5679], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "yt_dlp/extractor/musescore.py", "lines": [48, 48], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "yt_dlp/extractor/anvato.py", "lines": [23, 23], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "yt_dlp/extractor/iqiyi.py", "lines": [31, 31], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "yt_dlp/extractor/jamendo.py", "lines": [57, 57], "algorithm": "SHA-1", "what": "hash", "verdict": "safe"},
{"component": "", "file": "yt_dlp/extractor/instagram.py", "lines": [594, 595], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [166, 166], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "yt_dlp/extractor/huya.py", "lines": [95, 96], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "yt_dlp/extractor/huya.py", "lines": [138, 138], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "yt_dlp/downloader/bunnycdn.py", "lines": [44, 44], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/cda.py", "lines": [165, 165], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/twitcasting.py", "lines": [177, 177], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/dangalplay.py", "lines": [122, 122], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/douyutv.py", "lines": [175, 176], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/fptplay.py", "lines": [76, 76], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/kankanews.py", "lines": [37, 39], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/neteasemusic.py", "lines": [42, 42], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/nexx.py", "lines": [412, 413], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/vk.py", "lines": [65, 65], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/yahoo.py", "lines": [343, 343], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/yandexmusic.py", "lines": [123, 123], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/dacast.py", "lines": [123, 124], "algorithm": "SHA-1", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/iwara.py", "lines": [156, 156], "algorithm": "SHA-1", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/theplatform.py", "lines": [221, 221], "algorithm": "HMAC-SHA-1", "what": "mac", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/youtube/_base.py", "lines": [769, 769], "algorithm": "SHA-1", "what": "hash", "verdict": "unsafe"}
]}
```