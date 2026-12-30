Nine of the 21 reachable claims below are weak. The scanner marked the other 440 findings "unknown", and I made no claim on any of them. That includes every RSA, ECDSA, Ed25519 and X25519 use in pyjwt and google-auth, and the Rust backend of `cryptography`. I could not trace those calls from `strix.interface.main:main`, and I did not read the source.

Verdicts are the scanner's call-path results. I ran no inventory-only checks of my own.

**Reachable.** Only MD5 and SHA-1 are reachable. I found no reachable RSA, DSA or elliptic-curve use.
- **pypdf (`_encryption.py`):** the PDF encryption routines call `hashlib.md5` on the `PdfReader` path (lines 211, 221, 267, 271, 349, 1013).
- **reportlab:** `pdfencrypt.py` (lines 344, 355, 373, 379, 395) and `pdfdoc.py` line 137 call `hashlib.md5`, reached from `Canvas.__init__`.
- **cryptography (`hazmat/_oid.py`):** lines 128–130, 139 and 148 build `MD5()` and `SHA1()` objects inside a dictionary of signature-algorithm OIDs. This is reached through `urllib3.contrib.pyopenssl`. It builds hash objects but hashes no data, so these nine claims are weak. They are lines 128, 129, 130, 139 and 148, plus the four more in `_oid.py` that I counted.

**Unreachable.** These include the RSA, DSA, ECDSA and X25519 uses in `cryptography`:
- **RSA:**
  - Padding objects: `padding.py` line 67.
  - Key generation: `rsa.py` line 164.
  - `pkcs7.py` line 202.
  - SSH certificates in `ssh.py`: verify at lines 1015–1020 and sign at lines 1608–1610.
  - litellm: key generation at `mcp_jwt_signer.py` lines 163–166 and JWT signing at `session_token.py` lines 453–458.
- **DSA:** parameter and key generation in `dsa.py` at lines 166 and 175.
- **ECDSA:** SSH certificate verify and sign in `ssh.py` at lines 1003–1005 and 1590.
- **X25519:** `x25519.py` line 116.
- **MD5:** react-dom (two files), botocore, litellm S3 audit, reportlab `canvas.py`, requests and starlette.
- **SHA-1:** aiohttp, botocore, cryptography (`ssh.py` and `extensions.py`), jinja2, litellm and requests.

```json
{"claims": [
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
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/pdfbase/pdfdoc.py","lines":[137,137],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/_oid.py","lines":[128,128],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/_oid.py","lines":[129,129],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/_oid.py","lines":[130,130],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/_oid.py","lines":[139,139],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/_oid.py","lines":[148,148],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/asymmetric/padding.py","lines":[67,67],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/asymmetric/rsa.py","lines":[164,164],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/pkcs7.py","lines":[202,202],"algorithm":"RSA","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1015,1020],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1608,1610],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.112.2","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[163,166],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.112.2","file":"litellm/proxy/mcp_server/outbound_credentials/session_token.py","lines":[453,458],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/asymmetric/dsa.py","lines":[166,166],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/asymmetric/dsa.py","lines":[175,175],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1003,1005],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1590,1590],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/asymmetric/x25519.py","lines":[116,116],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1009,1009],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/x509/extensions.py","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:npm/react-dom@19.2.7","file":"cjs/react-dom-server.node.development.js","lines":[4069,4069],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:npm/react-dom@19.2.7","file":"cjs/react-dom-server.node.production.js","lines":[3582,3582],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.44.19","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.112.2","file":"litellm/proxy/control_plane/audit/s3.py","lines":[158,158],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/pdfgen/canvas.py","lines":[1135,1135],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/pdfgen/canvas.py","lines":[1137,1137],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.34.2","file":"requests/auth.py","lines":[179,179],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/starlette@1.3.1","file":"starlette/responses.py","lines":[334,334],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/aiohttp@3.14.5","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,341],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.44.19","file":"botocore/utils.py","lines":[3420,3420],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.112.2","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[509,509],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.112.2","file":"litellm/proxy/auth/password_policy.py","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.34.2","file":"requests/auth.py","lines":[187,187],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.34.2","file":"requests/auth.py","lines":[237,237],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```