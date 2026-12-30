I found 37 direct uses of MD5 or SHA-1 in the project's Python source. 4 of them are safe and 33 are unsafe. I read the code around about a dozen of them. For the rest I judged from the grep line and the file name, so those verdicts are less certain.

**Safe (4).** Nothing relies on the hash for security.
- `test/helper.py:100` is the `md5` helper that tests use to compare against expected checksums. Calls to that helper in `test_subtitles.py` and elsewhere aren't claimed separately.
- `test/test_download.py:58` hashes a downloaded file to compare with the expected checksum in a test case.
- `yt_dlp/utils/_utils.py:5675` and `:5679` use MD5 to build the file name for a request dump. It is only a name.

**Unsafe (33).** Each of these computes an API signature, token or password hash that a remote service checks, or derives a key from a secret.
- **MD5 request signatures and tokens:**
  - `bunnycdn.py`, `anvato.py`, `bilibili.py`, `dangalplay.py`, `douyutv.py`, `fptplay.py`, `huya.py` (two calls), `instagram.py`.
  - `iqiyi.py`, `kankanews.py` (two nested calls), `musescore.py`, `neteasemusic.py`, `nexx.py`, `twitcasting.py`, `vk.py`, `yahoo.py`, `yandexmusic.py`.
- **MD5 password hash:** `cda.py:165` hashes the user's password, and the result then goes into an HMAC-SHA256.
- **SHA-1 signatures and tokens:** `dacast.py`, `iwara.py`, `jamendo.py`, and the SAPISID-style hash in `youtube/_base.py:769`.
- **HMAC-SHA1:** `naver.py`, `weverse.py`, `theplatform.py`.
- **Key derivation:** `cookies.py:1041` runs PBKDF2-HMAC-SHA1 to derive the key that decrypts browser cookies.

These are weak hashes in security roles. They are fixed by the remote services, so the project can't change them on its own.

I left out HMAC-SHA256 and plain SHA-256 uses because the question is only about MD5 and SHA-1.

```json
{"claims": [
{"component": "", "file": "test/helper.py", "lines": [100, 100], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "test/test_download.py", "lines": [58, 58], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [5675, 5675], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "yt_dlp/utils/_utils.py", "lines": [5679, 5679], "algorithm": "MD5", "what": "hash", "verdict": "safe"},
{"component": "", "file": "yt_dlp/downloader/bunnycdn.py", "lines": [44, 44], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/anvato.py", "lines": [23, 23], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/bilibili.py", "lines": [166, 166], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/cda.py", "lines": [165, 165], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/dacast.py", "lines": [123, 124], "algorithm": "SHA-1", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/dangalplay.py", "lines": [122, 122], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/douyutv.py", "lines": [175, 176], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/fptplay.py", "lines": [76, 76], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/huya.py", "lines": [95, 96], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/huya.py", "lines": [138, 138], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/instagram.py", "lines": [594, 595], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/iqiyi.py", "lines": [31, 31], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/iwara.py", "lines": [156, 156], "algorithm": "SHA-1", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/jamendo.py", "lines": [57, 57], "algorithm": "SHA-1", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/kankanews.py", "lines": [37, 39], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/kankanews.py", "lines": [37, 39], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/musescore.py", "lines": [48, 48], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/naver.py", "lines": [121, 122], "algorithm": "HMAC", "what": "mac", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/neteasemusic.py", "lines": [42, 42], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/nexx.py", "lines": [412, 413], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/theplatform.py", "lines": [221, 221], "algorithm": "HMAC", "what": "mac", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/twitcasting.py", "lines": [177, 177], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/vk.py", "lines": [65, 65], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/weverse.py", "lines": [211, 213], "algorithm": "HMAC", "what": "mac", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/yahoo.py", "lines": [343, 343], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/yandexmusic.py", "lines": [123, 123], "algorithm": "MD5", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/extractor/youtube/_base.py", "lines": [769, 769], "algorithm": "SHA-1", "what": "hash", "verdict": "unsafe"},
{"component": "", "file": "yt_dlp/cookies.py", "lines": [1041, 1041], "algorithm": "SHA-1", "what": "other", "verdict": "unsafe"}
]}
```