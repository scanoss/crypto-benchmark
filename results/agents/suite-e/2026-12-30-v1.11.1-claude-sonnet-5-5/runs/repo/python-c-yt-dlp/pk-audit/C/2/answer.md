I found no public-key algorithm that the code names explicitly. The scanner's 143 findings are hashes, MACs, AES and TLS/certificate calls. There are no RSA, ECDSA, Ed25519, DH or ECDH key-generation, signing or key-agreement calls.

**Inventory of public-key uses.** The only ones are 17 certificate calls, all through Python's `ssl` module. These are `load_cert_chain`, `load_verify_locations` and `load_default_certs`. The calls do not fix a key type, because the certificate files decide it. So the algorithm is "unknown" for each. I could not confirm any of them is P-384, RSA-3072, ML-KEM or ML-DSA, so I flagged them all.

The TLS contexts, `wrap_socket` calls and cipher strings in `yt_dlp/networking/_helper.py` and the tests set the TLS configuration, not an algorithm. I did not report them as separate uses. The `set_ciphers` string at lines 140-141 names ECDH and DHE suites, but it is a configuration value, not a call that performs an operation.

**Where the certificate calls are:**
- **Production code:** `yt_dlp/networking/_helper.py` has the ones reachable in the application (lines 25, 28, 50 and 146-148).
- **Tests:** `test/test_websockets.py` has four reachable calls. The calls in `test/test_http_proxy.py`, `test/test_networking.py` and `test/test_networking_utils.py` are unreachable.

**Plan (nothing changed yet):**
1. Check the key type of the test certificate and key files (`testcert.pem` and the CA/client certs). Replace any that are not RSA-3072 or P-384.
2. For the production TLS in `_helper.py`, the key exchange and signatures come from the system `ssl` library and the servers it connects to. Moving to post-quantum algorithms needs a runtime with ML-KEM and ML-DSA support. The code itself would not need to change.
3. Restrict the cipher and group configuration once that runtime support exists.
4. Re-run the inventory to confirm.

```json
{"claims": [
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[25,25],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[28,28],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[50,50],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"yt_dlp/networking/_helper.py","lines":[146,148],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[98,98],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[111,111],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[112,112],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_websockets.py","lines":[122,122],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_http_proxy.py","lines":[136,136],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_http_proxy.py","lines":[187,187],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[311,311],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[359,359],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[384,384],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[797,797],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking.py","lines":[798,798],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking_utils.py","lines":[93,93],"algorithm":"unknown","what":"certificate","verdict":"flagged"},
{"component":"","file":"test/test_networking_utils.py","lines":[99,99],"algorithm":"unknown","what":"certificate","verdict":"flagged"}
]}
```