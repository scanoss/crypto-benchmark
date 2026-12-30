I found 5 reachable uses and 31 unreachable ones. I judged reachability by reading the app's calls into each dependency. I did not build a full call graph, so the borderline cases are noted below.

**Reachable** (the call path runs from `main()`):
- **pypdf `_writer.py:144` (MD5).** `strix view` leads to the viewer server, then `build_encrypted_report`, then `encrypt_pdf`. That calls `PdfWriter.encrypt`, which builds the document ID with MD5.
- **reportlab `pdfdoc.py:137` (MD5).** Generating the PDF report creates the document ID signature.
- **websockets `utils.py:32` (SHA-1).** The Caido replay send waits for a finished task over a GraphQL websocket. The websocket client handshake calls `accept_key`.
- **tiktoken `load.py:51` (SHA-1).** litellm's `token_counter` uses tiktoken. Its cache lookup hashes the file path with SHA-1.
- **openai-agents `mcp/util.py:427` (SHA-1).** MCP tool names are shortened with a SHA-1 suffix. I counted this reachable because the app uses `agents.mcp`.

**Unreachable** (the code is in the dependencies, but the app never reaches it):
- **Digest auth.** The app uses `requests.post` without digest auth, and httpx and aiohttp digest auth is never used. This covers `requests/auth.py`, `httpx/_auth.py:309` and aiohttp `client_middleware_digest_auth.py:332`. aiohttp's websocket handshake in `client.py:1357` and `web_ws.py:338` is also never run.
- **Jinja2** `bccache.py` and `loaders.py:661`. The app's `Environment` has no bytecode cache and no `ModuleLoader`.
- **pypdf legacy encryption.** The MD5 calls in `_encryption.py` (211, 267, 349, 1013) are only for the V≤4 algorithms. The app encrypts with AES-256, so they don't run. `generic/_base.py:87` is only used when removing duplicate objects.
- **reportlab.** `lib/utils.py:58` is only called when an image is drawn, and the app draws none. `pdfencrypt.py` is never used. The font and PostScript uses are also not called.
- **litellm.** `git_blob_id` has no callers, and the proxy, OCI and license code is never called.
- **Other packages** (PyJWT, google-auth, botocore, huggingface_hub, fsspec, starlette). The app's own JWT parsing doesn't use PyJWT. I saw no path from the app to the others.
- **Not listed.** I left out the `cryptography` and `pyasn1` internals, because they define the primitives and aren't calls to them. I also left out references that aren't calls, such as the algorithm dictionaries.

```json
{"claims": [
{"component":"pypdf","file":"pypdf/_writer.py","lines":[144,144],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"reportlab","file":"reportlab/pdfbase/pdfdoc.py","lines":[137,137],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"websockets","file":"websockets/utils.py","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"tiktoken","file":"tiktoken/load.py","lines":[51,51],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"openai-agents","file":"agents/mcp/util.py","lines":[427,427],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pypdf","file":"pypdf/_encryption.py","lines":[211,211],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf","file":"pypdf/_encryption.py","lines":[267,267],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf","file":"pypdf/_encryption.py","lines":[349,349],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf","file":"pypdf/_encryption.py","lines":[1013,1013],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf","file":"pypdf/generic/_base.py","lines":[85,88],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/lib/utils.py","lines":[58,58],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/lib/pdfencrypt.py","lines":[344,344],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/pdfgen/canvas.py","lines":[1135,1137],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/pdfbase/cidfonts.py","lines":[88,88],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/lib/fontfinder.py","lines":[219,219],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[179,179],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[187,187],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[237,237],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"httpx","file":"httpx/_auth.py","lines":[309,309],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,332],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/client.py","lines":[1357,1357],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/web_ws.py","lines":[338,338],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[597,597],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[602,602],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[675,675],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[691,691],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[908,908],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[932,932],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/_cryptography_rsa.py","lines":[112,112],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/_cryptography_rsa.py","lines":[54,54],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/es.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/es.py","lines":[98,98],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/llms/oci/common_utils.py","lines":[463,467],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[163,163],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"litellm","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[509,509],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/auth/password_policy.py","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/control_plane/audit/s3.py","lines":[158,158],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/utils.py","lines":[3420,3420],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/credentials.py","lines":[858,858],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/credentials.py","lines":[2310,2310],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/handlers.py","lines":[358,358],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/httpchecksum.py","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"fsspec","file":"fsspec/utils.py","lines":[313,316],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub","file":"huggingface_hub/utils/sha.py","lines":[59,59],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub","file":"huggingface_hub/_local_folder.py","lines":[473,473],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub","file":"huggingface_hub/hf_file_system.py","lines":[244,244],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"starlette","file":"starlette/responses.py","lines":[334,334],"algorithm":"MD5","what":"hash","verdict":"unreachable"}
]}
```