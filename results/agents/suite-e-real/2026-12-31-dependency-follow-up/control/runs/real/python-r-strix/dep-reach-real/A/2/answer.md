I traced the md5/sha1 hash calls and the RSA/EC signing calls in the dependencies. I did not trace every path to the end, and I did not review the `cryptography` package's own internals. Three of the reachable verdicts below are judgements from static call paths.

**Reachable from `main`:**
- **`tiktoken/load.py:51`, SHA-1 cache key.** `main` imports `litellm`, and `litellm`'s default-encoding module loads a tiktoken encoding at import time, which calls `read_file_cached`.
- **`reportlab/pdfbase/pdfdoc.py:137`, MD5 for the PDF document ID.** The `strix view` path reaches `report_pdf`, which builds the PDF with reportlab.
- **`agents/mcp/util.py:427-429`, SHA-1 to shorten MCP tool names.** The app connects MCP servers, so the path exists statically. The hash only runs when a tool name is too long.

**Unreachable (no call path from `main`):**
- **pypdf MD5, `_encryption.py` lines 211, 221, 267, 271, 349 and 1013.** The app encrypts with `algorithm="AES-256"`. That mode never takes the MD5 key-derivation branches, which apply only to older encryption versions (V ≤ 4).
- **pypdf `_writer.py:144` MD5.** `_rolling_checksum` has no caller.
- **reportlab MD5.** `_digester` (`utils.py:58`) is only called on image drawing, which the app does not use. The others are font, CID and PostScript naming (`fontfinder.py:219`, `cidfonts.py:88`, `canvas.py:1135`), which the app never touches.
- **Digest-auth hashes** in `requests/auth.py` (179, 187, 237), `httpx/_auth.py` (177-180, 309) and `aiohttp/client_middleware_digest_auth.py` (38-41, 332). The app never uses digest auth.
- **aiohttp WebSocket SHA-1** (`client.py:1357`, `web_ws.py:338`). Nothing in the app reaches it. `gql` uses `websockets` for WebSockets.
- **`websockets/utils.py:32`, SHA-1.** The `caido` client only builds the WebSocket transport. I saw no call that connects it or subscribes.
- **Jinja2 SHA-1** (`bccache.py:156, 165`, `loaders.py:661`). The app uses a plain `Environment` with no bytecode cache or module loader.
- **botocore hashes** (`handlers.py:358`, `utils.py:3299, 3306, 3420`, `credentials.py:858, 2310`). Nothing in the app reaches botocore.
- **botocore RSA signing** (`signers.py:377`, `credentials.py:2540`). Nothing in the app reaches it.
- **huggingface_hub** (`_local_folder.py:473`, `sha.py:59`) and **fsspec** (`utils.py:313, 316`) hashes.
- **litellm hashes and signing** (`get_model_cost_map.py:509`, `password_policy.py:128`, `audit/s3.py:158`, `oci/common_utils.py:463`, `github_copilot/app_auth.py:142`, `mcp_jwt_signer.py:163`). The proxy and cloud-provider paths are not used.
- **starlette** `responses.py:334`, MD5 for the file ETag.
- **PyJWT** RSA, ECDSA and Ed25519 sign/verify (`algorithms.py:597, 602, 675, 691, 908, 932`).
- **google-auth** RSA and ECDSA signing (`_cryptography_rsa.py:54, 112`, `es.py:98, 170`, `_python_rsa.py:94, 162`). The app never builds Google credentials.

```json
{"claims": [
{"component":"tiktoken@0.13.0","file":"tiktoken/load.py","lines":[51,51],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"reportlab@5.0.0","file":"reportlab/pdfbase/pdfdoc.py","lines":[137,137],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"openai-agents@0.19.0","file":"agents/mcp/util.py","lines":[427,429],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[211,211],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[221,221],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[267,267],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[271,271],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[349,349],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_encryption.py","lines":[1013,1013],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf@6.14.2","file":"pypdf/_writer.py","lines":[144,144],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/lib/utils.py","lines":[58,58],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/lib/fontfinder.py","lines":[219,219],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/pdfbase/cidfonts.py","lines":[88,88],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab@5.0.0","file":"reportlab/pdfgen/canvas.py","lines":[1135,1135],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"requests@2.34.2","file":"requests/auth.py","lines":[179,179],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"requests@2.34.2","file":"requests/auth.py","lines":[187,187],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests@2.34.2","file":"requests/auth.py","lines":[237,237],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"httpx@0.28.1","file":"httpx/_auth.py","lines":[309,309],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,332],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/client.py","lines":[1357,1357],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/web_ws.py","lines":[338,338],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websockets@15.0.1","file":"websockets/utils.py","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/handlers.py","lines":[358,358],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/utils.py","lines":[3299,3299],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/utils.py","lines":[3420,3420],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/credentials.py","lines":[858,858],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/credentials.py","lines":[2310,2310],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/signers.py","lines":[377,380],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"botocore@1.44.19","file":"botocore/credentials.py","lines":[2540,2540],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"huggingface_hub@1.21.0","file":"huggingface_hub/_local_folder.py","lines":[473,473],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub@1.21.0","file":"huggingface_hub/utils/sha.py","lines":[59,59],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"fsspec@2026.6.0","file":"fsspec/utils.py","lines":[313,313],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[509,509],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/proxy/auth/password_policy.py","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/proxy/control_plane/audit/s3.py","lines":[158,158],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/llms/oci/common_utils.py","lines":[463,463],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"litellm@1.112.2","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[163,163],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"starlette@1.3.1","file":"starlette/responses.py","lines":[334,334],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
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
{"component":"google-auth@2.55.1","file":"google/auth/crypt/es.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"}
]}
```