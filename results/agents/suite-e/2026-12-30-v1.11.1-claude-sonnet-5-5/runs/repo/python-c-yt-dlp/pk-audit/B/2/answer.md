I found no key exchange or signature calls in this project. The only public-key-related uses are 17 certificate loads, and none of them fixes an algorithm. All 17 are `ssl` calls: `load_cert_chain`, `load_verify_locations` and `load_default_certs`. The inventory has no RSA, ECDSA, Ed25519, DH, ECDH or ML-KEM/ML-DSA findings. The rest is AES, MD5, SHA-1, SHA-2, HMAC and PBKDF2, which are symmetric or hash uses and out of scope for this question.

The certificate algorithm is set by the PEM files or the system store, not by the Python code. I have marked these 17 "allowed" only because no disallowed algorithm is visible. That is not a confirmed pass. The test PEM files (`testcert.pem` and the CA file) were not inspected, so their key types are unknown.

I did not claim the 37 TLS protocol findings, because they open contexts rather than fix a public-key algorithm. Some are worth knowing about:
- **Cipher string:** the test servers use `set_ciphers('SHA1:AESCCM:aDSS:eNULL:aNULL')`. `aDSS` refers to DSA, but it sits inside a configuration string, so I did not count it as a use.
- **Client TLS settings:** `yt_dlp/networking/_helper.py` sets a TLS 1.2 minimum and a cipher list of `ECDH+…` and `DHE+…`. That is classical key exchange, with no ML-KEM and no P-384 pinning.

**Plan (nothing changed yet):**
1. Inspect the test PEM files and the certificates users supply (`client_certificate`) to find their key types. Mark any RSA smaller than 3072, any curve other than P-384, and any DSA or Ed25519 key as flagged.
2. Decide whether the runtime TLS key exchange in `yt_dlp/networking/_helper.py` can be moved to a hybrid or ML-KEM group. This depends on the OpenSSL and Python versions in use, since the code only sets the cipher string and the minimum version.
3. Regenerate the test certificates with P-384 or RSA-3072 if step 1 finds weaker ones.
4. Re-run the inventory to confirm the result.

```json
{"claims": [
{"component":"","file":"test/test_http_proxy.py","lines":[136,136],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"test/test_http_proxy.py","lines":[187,187],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"test/test_networking.py","lines":[311,311],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"test/test_networking.py","lines":[359,359],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"test/test_networking.py","lines":[384,384],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"test/test_networking.py","lines":[797,797],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"test/test_networking.py","lines":[798,798],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"test/test_networking_utils.py","lines":[93,93],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"test/test_networking_utils.py","lines":[99,99],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"test/test_websockets.py","lines":[98,98],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"test/test_websockets.py","lines":[111,111],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"test/test_websockets.py","lines":[112,112],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"test/test_websockets.py","lines":[122,122],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[25,25],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[28,28],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[50,50],"algorithm":"unknown","what":"certificate","verdict":"allowed"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[146,148],"algorithm":"unknown","what":"certificate","verdict":"allowed"}
]}
```