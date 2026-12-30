I found 11 weak-algorithm uses (MD5 or SHA-1) that the application's entry point reaches. Another 58 uses in dependencies are never reached. All of these claims are unconfirmed in one respect: I didn't trace the call graph from `strix.interface.main:main` all the way down. I matched what the app imports and calls against each dependency's source, so some verdicts are judgement calls. The three least certain are noted below.

**Reachable**
- **PDF report** (`strix/interface/viewer/report_pdf.py`, reached through the viewer command in `main`):
  - `reportlab` builds the document ID with MD5 (`pdfdoc.py:137`).
  - `pypdf` computes the encrypted-PDF document identifier with MD5 (`_writer.py:144`).
  - The report is encrypted with AES-256, which uses SHA-256 only. The `pypdf` MD5 calls for RC4 and AES-128 are never run.
- **Token counting:** `litellm.token_counter` is called in `context_budget.py`. That reaches the `tiktoken` cache-key SHA-1 (`load.py:51`).
- **MCP tools:** the app connects MCP servers through `openai-agents`. That reaches the SHA-1 tool-name shortener (`agents/mcp/util.py:427`). I couldn't confirm the app triggers it in practice, since it only fires for long tool names.
- **Uncertain call:** I marked the `reportlab` image-digest MD5 (`reportlab/lib/utils.py:58`) unreachable. It only runs when an image with a soft mask is drawn, and I didn't check whether the report embeds such images.

**Unreachable**
- **HTTP libraries:** the digest-auth, WebSocket-handshake and cnonce SHA-1/MD5 calls in `requests`, `httpx`, `aiohttp` and `websockets`. The app never uses digest auth or WebSockets.
- **`Jinja2`:** the SHA-1 in `bccache.py` and `ModuleLoader`. The app doesn't set up a bytecode cache or a module loader.
- **`PyJWT`:** all the RSA, ECDSA and Ed25519 sign and verify calls. They are only reached from an optional MCP client-credentials extension, which the app doesn't use.
- **`google-auth`:** the RSA and ECDSA signing and verifying calls.
- **`litellm`:**
  - Proxy and provider code: the licence RSA-PSS verify, the RSA key generation for the MCP JWT signer, the OCI RSA signing, the password-policy SHA-1, the audit-log MD5 and the cost-map SHA-1.
  - Other provider key loading: the GitHub Copilot RSA PEM key load, the ES256 key load in `jwt_signing.py`, and the MCP session-token PEM key loads.
- **Other dependencies:** `botocore`, `huggingface_hub`, `fsspec`, `starlette`, the rest of `pypdf` and `reportlab`, and `cryptography`'s key-identifier SHA-1.
- **Uncertain call:** I marked the `pypdf` SHA-1 object hash (`generic/_base.py:87`) unreachable. It only runs when duplicate objects are compressed, and I didn't confirm that `append`, `encrypt` or `write` never trigger that.

**Left out**
- **`urllib3`:** it picks MD5 or SHA-1 by fingerprint length through `getattr` (`util/ssl_.py:26`). That isn't a direct call, so I didn't list it.
- **`aiohttp`:** its MD5/SHA-1 digest tables (`client_middleware_digest_auth.py:38-41`) are references, not calls. I left them out, but the `aiohttp` cnonce SHA-1 call at line 332 is listed.
- **RSA, ECDSA, Ed25519 and key loads:** only the sign, verify and key-generation calls and the PEM key loads in the dependencies are listed. A few DER and JWK key-parsing paths are missing.
- **`pyasn1`, `pyasn1_modules`, `Pygments`:** these only hold OIDs or lexer keywords, with no crypto calls.

```json
{"claims": [
{"component":"reportlab@5.0.0","file":"reportlab/pdfbase/pdfdoc.py","lines":[137,137],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_writer.py","lines":[144,144],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"tiktoken@0.13.0","file":"tiktoken/load.py","lines":[51,51],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"openai-agents@0.19.0","file":"agents/mcp/util.py","lines":[427,427],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"reportlab@5.0.0","file":"reportlab/lib/utils.py","lines":[58,58],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/pdfgen/canvas.py","lines":[1135,1137],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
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
{"component":"pypdf@6.14.2","file":"pypdf/generic/_base.py","lines":[87,87],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/client.py","lines":[1357,1357],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/web_ws.py","lines":[338,338],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,332],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests@2.34.2","file":"requests/auth.py","lines":[179,179],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"requests@2.34.2","file":"requests/auth.py","lines":[187,187],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests@2.34.2","file":"requests/auth.py","lines":[237,237],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"httpx@0.28.1","file":"httpx/_auth.py","lines":[309,309],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websockets@15.0.1","file":"websockets/utils.py","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"starlette@1.3.1","file":"starlette/responses.py","lines":[334,334],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/httpchecksum.py","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/utils.py","lines":[3420,3420],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/auth.py","lines":[914,917],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/credentials.py","lines":[858,858],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/credentials.py","lines":[2310,2310],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/credentials.py","lines":[2540,2540],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/signers.py","lines":[377,380],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"fsspec@2026.6.0","file":"fsspec/utils.py","lines":[313,313],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"fsspec@2026.6.0","file":"fsspec/utils.py","lines":[316,316],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub@1.21.0","file":"huggingface_hub/utils/sha.py","lines":[59,59],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub@1.21.0","file":"huggingface_hub/_local_folder.py","lines":[473,473],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub@1.21.0","file":"huggingface_hub/hf_file_system.py","lines":[244,244],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[509,509],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/proxy/control_plane/audit/s3.py","lines":[158,158],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/proxy/auth/password_policy.py","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/proxy/auth/litellm_license.py","lines":[212,221],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[163,166],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/llms/oci/common_utils.py","lines":[463,467],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/llms/github_copilot/app_auth.py","lines":[142,142],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/llms/base_llm/auth/jwt_signing.py","lines":[43,43],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/proxy/mcp_server/outbound_credentials/session_token.py","lines":[186,186],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"cryptography@48.0.1","file":"cryptography/x509/extensions.py","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"PyJWT@2.13.0","file":"jwt/algorithms.py","lines":[597,597],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.13.0","file":"jwt/algorithms.py","lines":[602,602],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.13.0","file":"jwt/algorithms.py","lines":[675,675],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.13.0","file":"jwt/algorithms.py","lines":[691,691],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.13.0","file":"jwt/algorithms.py","lines":[828,835],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.13.0","file":"jwt/algorithms.py","lines":[840,847],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.13.0","file":"jwt/algorithms.py","lines":[908,908],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.13.0","file":"jwt/algorithms.py","lines":[932,932],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.1","file":"google/auth/crypt/_cryptography_rsa.py","lines":[54,54],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.1","file":"google/auth/crypt/_cryptography_rsa.py","lines":[112,112],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.1","file":"google/auth/crypt/es.py","lines":[98,98],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.1","file":"google/auth/crypt/es.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"}
]}
```