Within the dependencies I found 36 uses of RSA, ECDSA, Ed25519, MD5 and SHA-1. I treated 8 as reachable and 28 as unreachable. I found no DSA, ECDH or X25519 calls.

**How I decided reachability.** I read the source and followed calls by hand rather than running a call-graph tool. I treated the code the web interface runs as reachable, even though `app.launcher:main` starts it through `subprocess` and then runs `streamlit` on `webui/Main.py`. The `cli` path is a normal import.

**Reachable**
- **PyJWT, RSA (`jwt/algorithms.py`):** the app's `chatgpt_auth._verify_identity` calls `jwt.PyJWK.from_dict(..., "RS256")` and `jwt.decode(..., algorithms=["RS256"])`. These reach the RSA public-key construction (lines 675-678) and the RSA verify (687).
- **aiohttp `client.py:1357`, SHA-1:** `edge_tts` opens its connection with `session.ws_connect`, which runs the websocket accept-key check.
- **`tiktoken/load.py:52`, SHA-1:** `litellm` loads its tokenizer through `tiktoken`, whose file cache key is a SHA-1.
- **`litellm/litellm_core_utils/get_model_cost_map.py:58`, SHA-1:** it runs at `litellm` import time, which the LiteLLM adapter triggers.
- **`huggingface_hub/_local_folder.py:451`, SHA-1:** `faster_whisper` downloads its model through `huggingface_hub`, which names its incomplete-download files with this hash.
- **`streamlit/util.py:84`, MD5:** it is only a fallback if BLAKE2b is unavailable, but the call sits in a function that `streamlit` runs.

**Unreachable**
The app does not use these code paths. It uses `google-genai` with an API key only, `redis` without TLS, no websocket server, no digest auth, and no S3 or Bedrock.
- Other PyJWT algorithms: RSA signing, RSA-PSS, ECDSA and Ed25519.
- `google-auth`: RSA and ECDSA signing and verification.
- `aiohttp`: the server-side websocket accept key and the digest-auth client nonce.
- Other `websockets`, `httpx` digest auth, `Jinja2` bytecode cache, `protobuf`, `ImageIO` BSDF, `litellm` S3 and JWT signer, `botocore`, `redis` OCSP, `cryptography` key identifier, and other `huggingface_hub` hashing.

```json
{"claims": [
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[675,678],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[686,691],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[682,684],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[913,922],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[926,933],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[760,762],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[777,777],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[994,994],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[1018,1018],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.2","file":"google/auth/crypt/_cryptography_rsa.py","lines":[54,54],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.2","file":"google/auth/crypt/_cryptography_rsa.py","lines":[112,112],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.2","file":"google/auth/crypt/_python_rsa.py","lines":[94,94],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.2","file":"google/auth/crypt/_python_rsa.py","lines":[162,162],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[98,98],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"litellm@1.103.1","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[155,158],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"litellm@1.103.1","file":"litellm/integrations/s3_v2.py","lines":[371,373],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.103.1","file":"litellm/integrations/s3_v2.py","lines":[528,530],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.103.1","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/client.py","lines":[1357,1357],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,336],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/web_ws.py","lines":[337,339],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websockets@16.0","file":"websockets/utils.py","lines":[34,34],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"ImageIO@2.37.3","file":"imageio/plugins/_bsdf.py","lines":[644,644],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"ImageIO@2.37.3","file":"imageio/plugins/_bsdf.py","lines":[770,770],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub@1.8.0","file":"huggingface_hub/_local_folder.py","lines":[451,451],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"huggingface_hub@1.8.0","file":"huggingface_hub/utils/sha.py","lines":[59,59],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub@1.8.0","file":"huggingface_hub/hf_file_system.py","lines":[253,253],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"httpx@0.28.1","file":"httpx/_auth.py","lines":[309,309],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"tiktoken@0.12.0","file":"tiktoken/load.py","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"streamlit@1.66.1","file":"streamlit/util.py","lines":[84,84],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"protobuf@5.29.6","file":"google/protobuf/proto_builder.py","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.43.121","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.43.121","file":"botocore/httpchecksum.py","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.43.121","file":"botocore/utils.py","lines":[3406,3406],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.43.121","file":"botocore/auth.py","lines":[914,916],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"redis@5.2.0","file":"redis/ocsp.py","lines":[136,138],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"cryptography@50.0.2","file":"cryptography/x509/extensions.py","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```