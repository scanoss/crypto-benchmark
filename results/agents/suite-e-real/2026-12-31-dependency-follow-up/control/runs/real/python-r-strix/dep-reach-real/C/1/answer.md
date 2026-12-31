I could only settle part of the inventory. The scanner marks 128 findings reachable and 316 unreachable across the whole inventory. For RSA, DSA, EC, Ed25519, X25519, MD5 and SHA-1 in the Python dependencies, 53 findings carry the scanner's reachable or unreachable verdict, and I report those below. The remaining findings in those families are marked "unknown" by the scanner, and I did not trace them from `strix.interface.main:main`, so I left them out. They are not reported as reachable or unreachable.

The findings I left out:
- **Unknown reachability:** RSA, ECDSA, Ed25519 and X25519 uses in `cryptography`'s Python and Rust backends, in `google-auth` (`crypt/es.py`, `_python_rsa.py`), in `pyjwt` (`jwt/algorithms.py`) and in the `litellm` JWT signing and verification code. Many MD5 and SHA-1 hash uses in `botocore`, `aiohttp`, `fsspec`, `httpx`, `huggingface_hub`, `tiktoken`, `websockets`, `reportlab`, `pypdf` and `openai-agents` are also unknown.
- **Not Python:** the `react-dom` MD5 findings, which are JavaScript.

I did not read the call paths behind the verdicts I kept. They come from the scanner's call chains and reachability field.

**Reachable**
- **`cryptography` `_oid.py`, lines 128–130, 139 and 148:** MD5, SHA-1 and DSA-with-SHA-1 entries in the signature-OID-to-hash table. The scanner traces them from `urllib3.contrib.pyopenssl.inject_into_urllib3`, so these are table entries rather than calls that hash anything. Lines 130, 139 and 148 are not strictly MD5, but they are SHA-1 for ECDSA and DSA signatures.
- **`pypdf` `_encryption.py` (MD5):** reached through `PdfReader.__init__` → `_handle_encryption` → `Encryption.verify`. Line 1013 is reached through `PdfWriter.clone_document_from_reader`.
- **`reportlab`:** `pdfencrypt.py` MD5 is reached through `Canvas.__init__` → `setEncrypt`. `pdfdoc.py` MD5 is reached through `PDFDocument.__init__`.

**Unreachable**
- **MD5:** `botocore/compat.py:162`, `litellm/proxy/control_plane/audit/s3.py:158`, `reportlab/pdfgen/canvas.py:1135` and `:1137`, `requests/auth.py:179`, `starlette/responses.py:334`.
- **SHA-1:** `aiohttp` digest auth, `botocore/utils.py:3420`, `cryptography` (`ssh.py:1009`, `x509/extensions.py:72`, `x509/ocsp.py:34`), `jinja2` (`bccache.py`, `loaders.py`), `litellm` (`get_model_cost_map.py:509`, `password_policy.py:128`), `requests/auth.py:187` and `:237`.
- **RSA:**
  - OAEP in `cryptography` `padding.py:67`.
  - PKCS#1 v1.5 in `pkcs7.py:202`.
  - PKCS#1 v1.5 verify and sign in `ssh.py:1015-1020` and `1608-1610`.
  - Key generation in `rsa.py:164` and in `litellm` `mcp_jwt_signer.py:163-166`.
  - JWT RS256 signing in `litellm` `session_token.py:453-458`.
- **ECDSA and X25519:** `ssh.py:1003-1005` (ECDSA verify), `ssh.py:1590` (ECDSA sign) and `x25519.py:116` (X25519 exchange), all in `cryptography`.
- **DSA:** `cryptography` `dsa.py:166` and `:175` (parameter and key generation).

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
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[344,344],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[355,355],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[373,373],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[379,379],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[395,395],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/reportlab@5.0.0","file":"reportlab/pdfbase/pdfdoc.py","lines":[137,137],"algorithm":"MD5","what":"hash","verdict":"reachable"},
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
{"component":"pkg:pypi/requests@2.34.2","file":"requests/auth.py","lines":[237,237],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/asymmetric/padding.py","lines":[67,67],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/pkcs7.py","lines":[202,202],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1015,1020],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1608,1610],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/asymmetric/rsa.py","lines":[164,164],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.112.2","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[163,166],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.112.2","file":"litellm/proxy/mcp_server/outbound_credentials/session_token.py","lines":[453,458],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/asymmetric/x25519.py","lines":[116,116],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1003,1005],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1590,1590],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/asymmetric/dsa.py","lines":[166,166],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@48.0.1","file":"cryptography/hazmat/primitives/asymmetric/dsa.py","lines":[175,175],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"}
]}
```