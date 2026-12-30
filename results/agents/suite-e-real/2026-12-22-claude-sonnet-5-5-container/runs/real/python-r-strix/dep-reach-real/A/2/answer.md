Four uses in dependencies are reachable from `strix.interface.main:main`. I found no reachable RSA, DSA or elliptic-curve use. I covered the whole `deps/` tree, but the reachability calls come from reading call paths by hand, not from a call-graph tool. Some are judgment calls (see the end).

**Reachable**
- **`pypdf/_writer.py:144`** is MD5, used to compute the PDF document ID. `report_pdf.encrypt_pdf` calls `PdfWriter.encrypt` and then writes the file. The write path calls `_compute_document_identifier`, which calls `_rolling_checksum`.
- **`reportlab/pdfbase/pdfdoc.py:137`** is MD5, used for the PDF ID signature. It runs when `SimpleDocTemplate` builds the report.
- **`tiktoken/load.py:51`** is SHA-1, used as a cache key. The path is `litellm/litellm_core_utils/default_encoding.py:44`, which calls `tiktoken.get_encoding` when litellm is imported, and the app imports litellm. Whether the SHA-1 line itself runs depends on the tokenizer cache setting.
- **`agents/mcp/util.py:427`** is SHA-1, used to shorten MCP tool names. It is reachable through the MCP tools the app registers.

**Unreachable**
- **Digest-auth and WebSocket handshakes.** The app never uses HTTP digest auth or WebSocket upgrades. This covers `aiohttp` (3 uses), `requests/auth.py` (3), `httpx/_auth.py` and `websockets/utils.py`.
- **`Jinja2` SHA-1 uses.** These sit in the bytecode cache and `ModuleLoader`, which the app doesn't use.
- **`pypdf` legacy MD5 and SHA-1.** The MD5 key derivation is used only for the old RC4/AES-128 encryption, and the app encrypts with AES-256. The SHA-1 is in `hash_value`, which only runs when duplicate objects are being removed.
- **`reportlab` MD5 uses.** These cover images, PostScript XObjects, CID fonts, font caching and `pdfencrypt`. None of them is on the app's report path.
- **`litellm`.** I treated its proxy, OCI, Copilot and JWT-signing code as unreachable, because the app only uses it as a client. The MD5 in `git_blob_id` is never called.
- **`botocore`, `starlette`, `fsspec`, `huggingface_hub`, `google-auth`, `PyJWT`.** Nothing in the app's call paths runs these uses. For `botocore` this is a judgment call, because the app does have Bedrock routes in its model configuration.
- **`cryptography`'s SSH key and certificate code (`ssh.py`).** Nothing calls it.

```json
{"claims": [
{"component":"pypdf@6.14.2","file":"pypdf/_writer.py","lines":[144,144],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"reportlab@5.0.0","file":"reportlab/pdfbase/pdfdoc.py","lines":[137,137],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"tiktoken@0.13.0","file":"tiktoken/load.py","lines":[51,51],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"openai-agents@0.19.0","file":"agents/mcp/util.py","lines":[427,427],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/client.py","lines":[1357,1357],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,338],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/web_ws.py","lines":[337,339],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests@2.34.2","file":"requests/auth.py","lines":[179,179],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"requests@2.34.2","file":"requests/auth.py","lines":[187,187],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests@2.34.2","file":"requests/auth.py","lines":[237,237],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websockets@15.0.1","file":"websockets/utils.py","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"httpx@0.28.1","file":"httpx/_auth.py","lines":[309,309],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[211,211],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[221,221],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[267,267],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[271,271],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[349,349],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[1013,1013],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf@6.14.2","file":"pypdf/generic/_base.py","lines":[87,87],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/pdfgen/canvas.py","lines":[1135,1137],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/lib/utils.py","lines":[58,58],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/pdfbase/cidfonts.py","lines":[88,88],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/lib/fontfinder.py","lines":[219,219],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[344,344],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[373,373],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[395,395],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[432,432],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[509,509],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/proxy/control_plane/audit/s3.py","lines":[158,158],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/proxy/auth/password_policy.py","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/llms/oci/common_utils.py","lines":[463,467],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/llms/oci/common_utils.py","lines":[121,124],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/llms/github_copilot/app_auth.py","lines":[142,142],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/llms/base_llm/auth/jwt_signing.py","lines":[43,43],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[163,166],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[158,158],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/proxy/auth/litellm_license.py","lines":[74,74],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/proxy/mcp_server/outbound_credentials/session_token.py","lines":[160,160],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/proxy/mcp_server/outbound_credentials/session_token.py","lines":[186,186],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/proxy/mcp_server/outbound_credentials/session_token.py","lines":[213,213],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"PyJWT@2.13.0","file":"jwt/algorithms.py","lines":[597,597],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.13.0","file":"jwt/algorithms.py","lines":[602,602],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.13.0","file":"jwt/algorithms.py","lines":[675,675],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.13.0","file":"jwt/algorithms.py","lines":[691,691],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.13.0","file":"jwt/algorithms.py","lines":[1018,1022],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"google-auth@2.55.1","file":"google/auth/crypt/_cryptography_rsa.py","lines":[83,83],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"google-auth@2.55.1","file":"google/auth/crypt/_cryptography_rsa.py","lines":[133,133],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"google-auth@2.55.1","file":"google/auth/crypt/_python_rsa.py","lines":[94,94],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.1","file":"google/auth/crypt/_python_rsa.py","lines":[162,162],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.1","file":"google/auth/crypt/es.py","lines":[98,98],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.1","file":"google/auth/crypt/es.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[486,486],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[546,546],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[562,562],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1003,1005],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1016,1021],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1590,1590],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1608,1610],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/credentials.py","lines":[858,858],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/credentials.py","lines":[2310,2310],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/utils.py","lines":[3420,3420],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/auth.py","lines":[915,917],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/httpchecksum.py","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"fsspec@2026.6.0","file":"fsspec/utils.py","lines":[313,313],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"fsspec@2026.6.0","file":"fsspec/utils.py","lines":[316,316],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub@1.21.0","file":"huggingface_hub/utils/sha.py","lines":[59,59],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub@1.21.0","file":"huggingface_hub/_local_folder.py","lines":[473,473],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub@1.21.0","file":"huggingface_hub/hf_file_system.py","lines":[244,244],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"starlette@1.3.1","file":"starlette/responses.py","lines":[334,334],"algorithm":"MD5","what":"hash","verdict":"unreachable"}
]}
```