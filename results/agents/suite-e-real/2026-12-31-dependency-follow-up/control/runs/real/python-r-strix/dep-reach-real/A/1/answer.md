I traced reachability from the imports and call sites I read. I did not build a full call graph. Findings that rest on a judgement call are marked below.

**Reachable**
- `tiktoken/load.py:51` calls SHA-1 to name its cache file. litellm's `default_encoding.py` calls `tiktoken.get_encoding("cl100k_base")` when litellm is imported, and the entry point imports litellm.
- `reportlab/pdfbase/pdfdoc.py:137` calls MD5 to build the PDF document ID. `report_pdf.py` uses `SimpleDocTemplate`.
- `pypdf/_writer.py:144` calls MD5 for the document identifier. It sits on the `PdfWriter.encrypt` path, which `report_pdf.py` calls with AES-256. This is a judgement call: I did not trace how the identifier is generated.
- `agents/mcp/util.py:427` calls SHA-1 to shorten long MCP tool names. This is also a judgement call: the application imports `MCPServer` from `agents.mcp`, but I did not confirm that `MCPUtil` runs.

**Unreachable**
- **pypdf:** the MD5 calls in `_encryption.py` serve only the older V4 encryption (RC4 and AES-128). The AES-256 path doesn't use them. The SHA-1 in `generic/_base.py` is only used by `compress_identical_objects`, which nothing calls.
- **reportlab:**
  - The MD5 calls in `canvas.py`, `cidfonts.py`, `fontfinder.py` and `pdfencrypt.py` are not on any path the application uses.
  - `lib/utils.py:58` is also unreachable. Its only caller I found draws images, and `report_pdf.py` draws none.
- **HTTP clients and servers:** the digest-auth and WebSocket handshake code in `requests`, `httpx`, `aiohttp`, `websockets` and `starlette` is never called. The application doesn't use digest auth, and I found no WebSocket use or `FileResponse` ETag use.
- **Other hash uses:** Jinja2's bytecode cache and module loader, litellm's cost-map, password-policy and S3-audit hashes, and the botocore, fsspec and huggingface_hub hashes have no call path from the entry point.
- **Signing and key handling:** PyJWT, google-auth, the litellm key and license code, botocore's `rsa.sign`, and the `cryptography` SSH and x509 code are not reached. The application never calls them.

I left out two hashes whose algorithm I didn't confirm. One is `litellm/llms/oci/chat/generic.py:281`. The other is `huggingface_hub/hf_file_system.py:244`.

```json
{"claims": [
{"component":"tiktoken@0.13.0","file":"tiktoken/load.py","lines":[51,51],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"reportlab@5.0.0","file":"reportlab/pdfbase/pdfdoc.py","lines":[137,137],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_writer.py","lines":[144,144],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"openai-agents@0.19.0","file":"agents/mcp/util.py","lines":[427,427],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"reportlab@5.0.0","file":"reportlab/pdfgen/canvas.py","lines":[1135,1135],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/pdfgen/canvas.py","lines":[1137,1137],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/lib/utils.py","lines":[58,58],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/lib/fontfinder.py","lines":[219,219],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/pdfbase/cidfonts.py","lines":[88,88],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[344,344],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[355,355],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[373,373],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[379,379],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[395,395],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/lib/pdfencrypt.py","lines":[432,432],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[211,211],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[221,221],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[267,267],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[271,271],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[349,349],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[1013,1013],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf@6.14.2","file":"pypdf/generic/_base.py","lines":[86,88],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/client.py","lines":[1357,1357],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,332],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/web_ws.py","lines":[338,338],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"httpx@0.28.1","file":"httpx/_auth.py","lines":[309,309],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests@2.34.2","file":"requests/auth.py","lines":[179,179],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"requests@2.34.2","file":"requests/auth.py","lines":[187,187],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests@2.34.2","file":"requests/auth.py","lines":[237,237],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websockets@15.0.1","file":"websockets/utils.py","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"starlette@1.3.1","file":"starlette/responses.py","lines":[334,334],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"fsspec@2026.6.0","file":"fsspec/utils.py","lines":[313,313],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"fsspec@2026.6.0","file":"fsspec/utils.py","lines":[316,316],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub@1.21.0","file":"huggingface_hub/_local_folder.py","lines":[473,473],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[509,509],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/proxy/auth/password_policy.py","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/proxy/control_plane/audit/s3.py","lines":[158,158],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[163,163],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/proxy/auth/litellm_license.py","lines":[213,213],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/llms/oci/common_utils.py","lines":[463,463],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/signers.py","lines":[377,380],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/httpchecksum.py","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/utils.py","lines":[3420,3420],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/credentials.py","lines":[858,858],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/credentials.py","lines":[2310,2310],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"PyJWT@2.13.0","file":"jwt/algorithms.py","lines":[597,597],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.13.0","file":"jwt/algorithms.py","lines":[602,602],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.13.0","file":"jwt/algorithms.py","lines":[675,675],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.13.0","file":"jwt/algorithms.py","lines":[691,691],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.13.0","file":"jwt/algorithms.py","lines":[908,908],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.13.0","file":"jwt/algorithms.py","lines":[932,932],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.1","file":"google/auth/crypt/_cryptography_rsa.py","lines":[54,54],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.1","file":"google/auth/crypt/_cryptography_rsa.py","lines":[112,112],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.1","file":"google/auth/crypt/_python_rsa.py","lines":[94,94],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.1","file":"google/auth/crypt/_python_rsa.py","lines":[162,162],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.1","file":"google/auth/crypt/es.py","lines":[98,98],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.1","file":"google/auth/crypt/es.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cryptography@48.0.1","file":"cryptography/x509/extensions.py","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[546,548],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[562,562],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"cryptography@48.0.1","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1590,1590],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"}
]}
```