I could only give verdicts for findings where the scanner reports a definite reachability. I read those from its inventory. I did not open any source files or trace call paths myself.

The scanner marks 440 findings "unknown", and I left those out. They include the pyjwt RSA/ECDSA code, google-auth, litellm's OCI and license signing, the cryptography Rust backend, most `hashlib.sha1` calls, and some `hashlib.md5` calls. So this list is not complete. Anything you don't see here has no verdict.

**Reachable**
- **MD5, pypdf:** `pypdf/_encryption.py` lines 211, 221, 267, 271, 349 and 1013. They are reached through `PdfReader` encryption handling and the `PdfWriter` clone path.
- **MD5, reportlab:** `reportlab/lib/pdfencrypt.py` lines 344, 355, 373, 379 and 395, plus `reportlab/pdfbase/pdfdoc.py` line 137. They are reached through `Canvas` setup and `setEncrypt`.
- **MD5 and SHA-1 in cryptography:** `cryptography/hazmat/_oid.py` lines 128, 129, 130, 139 and 148. These are hash-object constructors in a signature-OID table. The scanner's chain reaches them via `urllib3.contrib.pyopenssl`. They create hash objects but do not hash any data.

**Unreachable**
- **RSA, DSA, EC and X25519 in cryptography:**
  - RSA-OAEP in `padding.py`.
  - RSA key generation in `rsa.py`.
  - The RSA PKCS#1 v1.5 padding check in `pkcs7.py`.
  - RSA and ECDSA sign and verify in `ssh.py`.
  - DSA key and parameter generation.
  - The X25519 exchange.
- **RSA in litellm:** key generation in `mcp_jwt_signer.py`, and the RS256 JWT sign in `session_token.py`.
- **MD5:** botocore, litellm's S3 audit code, reportlab's canvas, requests and starlette.
- **SHA-1:** aiohttp digest auth, botocore utils, `cryptography/x509`, jinja2, litellm, and requests.

```json
{"claims": [
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/asymmetric/padding.py","lines":[67,67],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/asymmetric/rsa.py","lines":[164,164],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/pkcs7.py","lines":[202,202],"algorithm":"RSA","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1015,1020],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1608,1610],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1003,1005],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1590,1590],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1009,1009],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/asymmetric/dsa.py","lines":[166,166],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/asymmetric/dsa.py","lines":[175,175],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/asymmetric/x25519.py","lines":[116,116],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/x509/extensions.py","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/x509/ocsp.py","lines":[34,34],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.112.2","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[163,166],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.112.2","file":"litellm/proxy/mcp_server/outbound_credentials/session_token.py","lines":[453,458],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.112.2","file":"litellm/proxy/control_plane/audit/s3.py","lines":[158,158],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.112.2","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[509,509],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.112.2","file":"litellm/proxy/auth/password_policy.py","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.44.19","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.44.19","file":"botocore/utils.py","lines":[3420,3420],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/pdfgen/canvas.py","lines":[1135,1135],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/pdfgen/canvas.py","lines":[1137,1137],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.34.2","file":"requests/auth.py","lines":[179,179],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.34.2","file":"requests/auth.py","lines":[187,187],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.34.2","file":"requests/auth.py","lines":[237,237],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/starlette@1.3.1","file":"starlette/responses.py","lines":[334,334],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/aiohttp@3.14.5","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,341],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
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
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[344,344],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[355,355],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[373,373],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[379,379],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[395,395],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/pdfbase/pdfdoc.py","lines":[137,137],"algorithm":"MD5","what":"hash","verdict":"reachable"}
]}
```