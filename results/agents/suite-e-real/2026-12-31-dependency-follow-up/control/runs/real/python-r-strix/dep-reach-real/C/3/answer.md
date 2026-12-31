Almost all of the Python findings that the scanner could resolve are unreachable. The only reachable uses are MD5 and SHA-1, and they are in `cryptography`, `pypdf` and `reportlab`. The scanner gave about 440 findings no verdict ("unknown"). I did not trace those by hand, so they are not in the list. I also left out the two npm `react-dom` MD5 findings because they aren't Python.

I took each verdict from the scanner's reachability result and, for reachable ones, from its call chain. I did not verify those chains in the source myself.

**Reachable**
- **MD5, `cryptography` `_oid.py:128`:** a table entry that `hashes.MD5()` builds. The scanner's chain reaches it through urllib3's pyopenssl setup, which I did not check.
- **SHA-1, `cryptography` `_oid.py:129`, `130`, `139`, `148`:** the same kind of table entries, with the same chain.
- **MD5, `pypdf` `_encryption.py`:** lines 211, 221, 267, 271, 349 and 1013. The chain starts at `PdfReader.__init__` and `PdfWriter.clone_document_from_reader`.
- **MD5, `pypdf` `_writer.py:144`:** the scanner left this one as "unknown". I marked it reachable because the app's `report_pdf.py` imports `PdfWriter`. I did not trace a call path to it.
- **MD5, `reportlab` `pdfencrypt.py`:** lines 344, 355, 373, 379, 395 and 432. The chain starts at `Canvas.__init__` and `setEncrypt`. Line 432 was "unknown", but it is in the same encryption-key routine as the other `pdfencrypt.py` lines, so I treated it as reachable.
- **MD5, `reportlab` `pdfdoc.py:137`:** reached from `Canvas.__init__` through `PDFDocument.__init__`.

**Unreachable**
- **RSA:**
  - `cryptography` `padding.py:67` (OAEP, listed twice as findings 167 and 168).
  - `cryptography` `rsa.py:164` (key generation).
  - `cryptography` `pkcs7.py:202`.
  - `cryptography` `ssh.py:1015-1020` and `1608-1610`.
  - `litellm` `mcp_jwt_signer.py:163-166` (key generation).
  - `litellm` `session_token.py:453-458` (RS256 signing).
- **DSA:** `cryptography` `dsa.py:166` (parameter generation) and `175` (key generation).
- **X25519:** `cryptography` `x25519.py:116` (exchange).
- **ECDSA:** `cryptography` `ssh.py:1003-1005` (verify) and `1590` (sign).
- **MD5:**
  - `botocore` `compat.py:162`.
  - `litellm` `s3.py:158`.
  - `reportlab` `canvas.py:1135` and `1137`.
  - `requests` `auth.py:179`.
  - `starlette` `responses.py:334`.
- **SHA-1:**
  - `aiohttp` `client_middleware_digest_auth.py:332-341`.
  - `botocore` `utils.py:3420`.
  - `cryptography` `ssh.py:1009`, `extensions.py:72` and `ocsp.py:34`.
  - `jinja2` `bccache.py:156` and `165`, and `loaders.py:661`.
  - `litellm` `get_model_cost_map.py:509` and `password_policy.py:128`.
  - `requests` `auth.py:187` and `237`.

```json
{"claims": [
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/_oid.py","lines":[128,128],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/_oid.py","lines":[129,129],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/_oid.py","lines":[130,130],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/_oid.py","lines":[139,139],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/_oid.py","lines":[148,148],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[211,211],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[221,221],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[267,267],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[271,271],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[349,349],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[1013,1013],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/pypdf@6.14.2","file":"pypdf/_writer.py","lines":[144,144],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[344,344],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[355,355],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[373,373],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[379,379],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[395,395],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[432,432],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/pdfbase/pdfdoc.py","lines":[137,137],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/asymmetric/padding.py","lines":[67,67],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/asymmetric/rsa.py","lines":[164,164],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/pkcs7.py","lines":[202,202],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1015,1020],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1608,1610],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.112.2","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[163,166],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.112.2","file":"litellm/proxy/mcp_server/outbound_credentials/session_token.py","lines":[453,458],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/asymmetric/dsa.py","lines":[166,166],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/asymmetric/dsa.py","lines":[175,175],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/asymmetric/x25519.py","lines":[116,116],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1003,1005],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1590,1590],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.44.19","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.112.2","file":"litellm/proxy/control_plane/audit/s3.py","lines":[158,158],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/pdfgen/canvas.py","lines":[1135,1135],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/pdfgen/canvas.py","lines":[1137,1137],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.34.2","file":"requests/auth.py","lines":[179,179],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/starlette@1.3.1","file":"starlette/responses.py","lines":[334,334],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/aiohttp@3.14.5","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,341],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.44.19","file":"botocore/utils.py","lines":[3420,3420],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1009,1009],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/x509/extensions.py","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/x509/ocsp.py","lines":[34,34],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.112.2","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[509,509],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.112.2","file":"litellm/proxy/auth/password_policy.py","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.34.2","file":"requests/auth.py","lines":[187,187],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.34.2","file":"requests/auth.py","lines":[237,237],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```