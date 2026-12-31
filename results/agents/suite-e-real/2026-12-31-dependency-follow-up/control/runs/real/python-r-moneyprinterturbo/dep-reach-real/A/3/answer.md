From `app.launcher:main`, three uses in dependencies are reachable and the rest are not. This was static tracing, and I did not run the code. I treated only the `cli` branch as a call path. The `webui` branch starts Streamlit as a separate process through `subprocess.call`, so I did not follow it.

**Reachable**
- **`aiohttp` `client.py:1357`:** SHA-1 for the WebSocket accept check. `edge_tts` `Communicate.stream` calls `session.ws_connect`, and the app's Azure TTS code calls that stream.
- **`litellm` `get_model_cost_map.py:58`:** SHA-1 in `git_blob_id`. It runs when `litellm` is imported, and the app's `litellm` adapter imports it.
- **`tiktoken` `load.py:52`:** SHA-1 of the cache key. `litellm`'s `default_encoding` loads its bundled encodings through `tiktoken`.

**Unreachable**
- **No path from `cli`:**
  - The server-side WebSocket code in `aiohttp`.
  - Digest authentication in `aiohttp`, `requests` and `httpx`.
  - The `Jinja2` bytecode cache, and `ModuleLoader`, which `litellm` does not use.
  - `redis` script hashing and OCSP. The app only calls `eval`, and `redis_manager` is not on the `cli` path.
  - `itsdangerous`, `botocore`, `imageio`, `protobuf`, `websockets`, `websocket-client` and the `genai` local tokenizer. The app's code reaches none of these calls.
- **`huggingface_hub`:**
  - `_local_folder.py:451` only runs in local-dir download mode, and `faster_whisper` is never given an output directory.
  - `HfFileSystem` and `git_hash` are not called.
- **Signing and key handling in `google-auth`, `PyJWT` and `litellm`:** this only runs with service-account, Vertex, JWT, OCI or proxy features, and the app uses none of them. The `genai` client in the app is created without Vertex credentials.
- **`urllib3` `ssl_.py:25-28`:** I left this out. It only looks up `hashlib.md5` and `hashlib.sha1` in a map and never calls them. The call itself is in `assert_fingerprint`, which I did not trace.
- **`cryptography`:** the package only wraps and type-checks keys here, so I found no direct call to report.

I did not trace every internal call edge. The unreachable verdicts rest on not finding the app or its libraries calling these paths.

```json
{"claims": [
{"component":"aiohttp@3.14.5","file":"aiohttp/client.py","lines":[1357,1357],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"litellm@1.103.1","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"tiktoken@0.12.0","file":"tiktoken/load.py","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/web_ws.py","lines":[338,338],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,332],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests@2.33.1","file":"requests/auth.py","lines":[148,148],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"requests@2.33.1","file":"requests/auth.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests@2.33.1","file":"requests/auth.py","lines":[205,205],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"httpx@0.28.1","file":"httpx/_auth.py","lines":[309,309],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub@1.8.0","file":"huggingface_hub/_local_folder.py","lines":[451,451],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub@1.8.0","file":"huggingface_hub/utils/sha.py","lines":[59,59],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub@1.8.0","file":"huggingface_hub/hf_file_system.py","lines":[253,253],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"ImageIO@2.37.3","file":"imageio/plugins/_bsdf.py","lines":[644,644],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"ImageIO@2.37.3","file":"imageio/plugins/_bsdf.py","lines":[770,770],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"websockets@16.0","file":"websockets/utils.py","lines":[34,34],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websocket-client@1.9.0","file":"websocket/_handshake.py","lines":[200,200],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.43.121","file":"botocore/httpchecksum.py","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.43.121","file":"botocore/utils.py","lines":[3406,3406],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.43.121","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.43.121","file":"botocore/credentials.py","lines":[858,858],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.43.121","file":"botocore/credentials.py","lines":[2310,2310],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"redis@5.2.0","file":"redis/commands/core.py","lines":[5480,5480],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"redis@5.2.0","file":"redis/commands/core.py","lines":[5551,5551],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"redis@5.2.0","file":"redis/ocsp.py","lines":[25,31],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"redis@5.2.0","file":"redis/ocsp.py","lines":[32,36],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"redis@5.2.0","file":"redis/ocsp.py","lines":[37,42],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"itsdangerous@2.2.0","file":"itsdangerous/signer.py","lines":[45,45],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"protobuf@5.29.6","file":"google/protobuf/proto_builder.py","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google-genai@2.11.0","file":"google/genai/_local_tokenizer_loader.py","lines":[167,167],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.103.1","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[84,84],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"litellm@1.103.1","file":"litellm/integrations/s3_v2.py","lines":[371,373],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.103.1","file":"litellm/integrations/s3_v2.py","lines":[528,530],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.103.1","file":"litellm/llms/oci/common_utils.py","lines":[331,335],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm@1.103.1","file":"litellm/proxy/auth/litellm_license.py","lines":[192,200],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm@1.103.1","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[155,158],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[683,683],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[688,688],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[914,921],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[761,761],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[777,777],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[994,994],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[1018,1018],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.2","file":"google/auth/crypt/_cryptography_rsa.py","lines":[54,54],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.2","file":"google/auth/crypt/_cryptography_rsa.py","lines":[112,112],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.2","file":"google/auth/crypt/_python_rsa.py","lines":[94,94],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.2","file":"google/auth/crypt/_python_rsa.py","lines":[162,162],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[98,98],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"}
]}
```