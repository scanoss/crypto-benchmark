Only three uses in the dependencies are reachable from `strix.interface.main:main`. I found about 70 others in the source, and none of them has a call path from the entry point.

The reachability analysis is partly my own judgement. The scanner marked most findings "unknown", so I built an import graph from `main.py` and read the call sites. I did not build a full call graph.

**Reachable**
- **PDF export path:** the chain is `main` → `viewer.cli.run_view` → `viewer/server.py` → `report_pdf.build_encrypted_report`.
- `pypdf/_writer.py:144` (MD5): `writer.encrypt(..., algorithm="AES-256")` calls `generate_file_identifiers`, which calls `_compute_document_identifier` and then `_rolling_checksum`.
- `reportlab/pdfbase/pdfdoc.py:137` (MD5): every `SimpleDocTemplate.build` creates the document signature this way.
- `tiktoken/load.py:51` (SHA-1): this is the least certain of the three. `context_budget.count_tokens` calls `litellm.token_counter`, and the Python fallback loads the `cl100k_base` encoding and hashes the blob path for its cache key. If litellm's native tokenizer extension is installed, this path isn't used. That extension isn't in `deps/`.

**Unreachable**
- **pypdf:**
  - MD5 in the legacy RC4/AES-128 code (`_encryption.py`) is not run, because AES-256 uses V5 and skips it.
  - The SHA-1 in `generic/_base.py:87` is only called by `compress_identical_objects` and incremental writes, which the app doesn't use.
- **reportlab:** the MD5 calls are in PDF encryption, PostScript XObjects, image naming, font finding and CID fonts. The app's report draws no images and sets no encryption.
- **jinja2:** the app uses `Environment` without a bytecode cache, so the SHA-1 in `bccache.py` isn't called. The `ModuleLoader` SHA-1 in `loaders.py` isn't called either.
- **requests and httpx:** the SHA-1 and MD5 calls are in digest auth only, and the app never sets it.
- **aiohttp and websockets:** the SHA-1 calls are in the websocket handshake and digest-auth code, which the app doesn't use.
- **starlette:** the MD5 etag is in `FileResponse`, and the app doesn't use it.
- **openai-agents:** `agents/mcp/util.py:427` is only reached through `MCPUtil.get_all_function_tools`. The app wraps MCP tools itself and doesn't use that path.
- **litellm:**
  - The proxy, license, OAuth binding, session token, JWT signer, password policy and S3 audit code isn't called.
  - The provider-specific signers (GitHub Copilot app auth, OCI, ES256 internal issuer) are only reached by configuring that provider. I treated them as not reached.
  - `git_blob_id` has no callers.
- **PyJWT, google-auth and botocore (RSA/EC signing):** the app doesn't use these packages' signing code.
- **cryptography:** nothing the app reaches calls RSA, DSA, EC or Ed25519 here (pypdf only uses AES). I list its generate, sign and verify call sites as unreachable.
- **huggingface_hub and fsspec:** the SHA-1 and MD5 calls are for cache keys and file hashes in code the app never reaches.

I left out `urllib3/util/ssl_.py:25`, which only looks up hash functions by name and doesn't call one. I also left out the Rust sources in the inventory, which aren't in the dependency tree I read.

```json
{"claims": [
{"component":"pypdf","file":"pypdf/_writer.py","lines":[144,144],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"reportlab","file":"reportlab/pdfbase/pdfdoc.py","lines":[137,137],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"tiktoken","file":"tiktoken/load.py","lines":[51,51],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pypdf","file":"pypdf/_encryption.py","lines":[211,211],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf","file":"pypdf/_encryption.py","lines":[221,221],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf","file":"pypdf/_encryption.py","lines":[267,267],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf","file":"pypdf/_encryption.py","lines":[271,271],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf","file":"pypdf/_encryption.py","lines":[349,349],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf","file":"pypdf/_encryption.py","lines":[1013,1013],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf","file":"pypdf/generic/_base.py","lines":[87,87],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/pdfgen/canvas.py","lines":[1135,1135],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/pdfgen/canvas.py","lines":[1137,1137],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/lib/utils.py","lines":[58,58],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/lib/pdfencrypt.py","lines":[344,344],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/lib/pdfencrypt.py","lines":[355,355],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/lib/pdfencrypt.py","lines":[373,373],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/lib/pdfencrypt.py","lines":[379,379],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/lib/pdfencrypt.py","lines":[395,395],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/lib/pdfencrypt.py","lines":[432,432],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/lib/fontfinder.py","lines":[219,219],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/pdfbase/cidfonts.py","lines":[88,88],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"Jinja2","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[179,179],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[187,187],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[237,237],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"httpx","file":"httpx/_auth.py","lines":[309,309],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/client.py","lines":[1357,1357],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,332],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/web_ws.py","lines":[338,338],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websockets","file":"websockets/utils.py","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"starlette","file":"starlette/responses.py","lines":[334,334],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"openai-agents","file":"agents/mcp/util.py","lines":[427,427],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"litellm","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[509,509],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/control_plane/audit/s3.py","lines":[158,158],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/auth/password_policy.py","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[163,166],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/mcp_server/outbound_credentials/session_token.py","lines":[453,458],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/mcp_server/oauth_identity_binding.py","lines":[147,154],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/auth/litellm_license.py","lines":[213,221],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/llms/github_copilot/app_auth.py","lines":[336,340],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/llms/oci/common_utils.py","lines":[463,467],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/llms/base_llm/auth/jwt_signing.py","lines":[115,115],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pyjwt","file":"jwt/algorithms.py","lines":[675,675],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pyjwt","file":"jwt/algorithms.py","lines":[691,691],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/es.py","lines":[98,98],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/es.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/_python_rsa.py","lines":[94,94],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/_python_rsa.py","lines":[162,162],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"botocore","file":"botocore/signers.py","lines":[377,381],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"botocore","file":"botocore/utils.py","lines":[3299,3299],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/utils.py","lines":[3306,3306],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/utils.py","lines":[3420,3420],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/credentials.py","lines":[858,858],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/credentials.py","lines":[2310,2310],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/httpchecksum.py","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub","file":"huggingface_hub/utils/sha.py","lines":[59,59],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub","file":"huggingface_hub/_local_folder.py","lines":[473,473],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub","file":"huggingface_hub/hf_file_system.py","lines":[244,244],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"fsspec","file":"fsspec/utils.py","lines":[313,313],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"fsspec","file":"fsspec/utils.py","lines":[316,316],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/asymmetric/rsa.py","lines":[170,170],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/asymmetric/dsa.py","lines":[172,172],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/asymmetric/ed25519.py","lines":[67,67],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/asymmetric/x25519.py","lines":[77,77],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1003,1005],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1015,1020],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1590,1590],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1608,1610],"algorithm":"RSA","what":"signature","verdict":"unreachable"}
]}
```