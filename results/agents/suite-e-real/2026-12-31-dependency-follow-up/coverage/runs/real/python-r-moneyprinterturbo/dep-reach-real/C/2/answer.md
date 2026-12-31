Only a few uses are reachable from `app.launcher:main`. I checked the `cli` path by reading source and did not run anything. I did not list the RSA, EC, DSA or Ed25519 code inside `cryptography`'s Python and Rust sources (the library itself). I only listed uses in the other dependencies, plus the PyJWT calls that feed into it.

**How I judged reachability**
- `main` has two branches. The `cli` branch calls `cli.run_cli`. The `webui` branch starts Streamlit as a separate process with `subprocess.call`, so I did not count anything that only runs inside that process (Streamlit, Starlette's `FileResponse`, `app/controllers`).
- From `run_cli`, the chain goes through `task.start`, then `llm.generate_script`, `voice.tts` and `subtitle.create`. I took these dependencies to be reachable on that chain:
  - `litellm`: `adapters/litellm.py` calls `litellm.completion`.
  - `PyJWT`: `chatgpt_oauth.generate_text` reaches `chatgpt_auth._verify_identity`, which calls `jwt.decode` with RS256.
  - `edge_tts`: it opens its connection with `aiohttp`'s `ws_connect`.
  - `faster_whisper`: it calls `huggingface_hub.snapshot_download`.

**Reachable**
- **PyJWT RSA:** `jwt/algorithms.py` lines 675–678 build the RSA public key from the JWK. Lines 686–688 verify the signature with PKCS1v15.
- **SHA-1:**
  - `aiohttp/client.py:1357` is the WebSocket accept check that `edge_tts` triggers.
  - `litellm/litellm_core_utils/get_model_cost_map.py:58` is `git_blob_id`, which runs when the model cost map loads.
  - `tiktoken/load.py:52` builds the cache key, and `litellm` loads tiktoken encodings.
  - `huggingface_hub/_local_folder.py:451` is a short filename hash used by the `snapshot_download` call from `faster_whisper`.
- **MD5:** none reachable.

**Unreachable**
- **Asymmetric**
  - PyJWT: ECDSA, RSA-PSS and EdDSA are defined but never used, because the app only accepts RS256.
  - `google-auth`: RSA and ECDSA signers. The app uses Gemini with an API key, so no signing happens.
  - `litellm`: OCI RSA signing, the license PSS verify, and the MCP signer key generation.
  - `redis`: OCSP verification.
  - `botocore`: CloudFront RSA signing and the roles-anywhere signing at `credentials.py:2540`.
  - `urllib3`: pyopenssl key loading.
- **SHA-1**
  - `aiohttp`: the digest-auth middleware and the server-side WebSocket code.
  - `requests` and `httpx`: digest auth.
  - `jinja2`: the template cache.
  - `itsdangerous`.
  - `redis`: script hashing.
  - `websockets` and `websocket-client`: `dashscope` is called over plain HTTP, so no WebSocket is opened.
  - `botocore`.
  - `google-genai`.
  - `protobuf`.
  - `huggingface_hub`: `utils/sha.py`, which only runs on upload.
- **MD5**
  - `requests/auth.py`, `starlette/responses.py` and `streamlit/util.py`: Streamlit and the API run outside the CLI path.
  - `botocore`.
  - `fsspec`.
  - `imageio` `_bsdf.py`.
  - `litellm` `s3_v2.py`.
  - `huggingface_hub/hf_file_system.py`.

The edge cases are the Hugging Face hash and the tiktoken cache key. I judged those by following the call chain by hand, so they are less certain than the others.

```json
{"claims": [
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[675,678],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[686,688],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"aiohttp","file":"aiohttp/client.py","lines":[1357,1357],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"litellm","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"tiktoken","file":"tiktoken/load.py","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"huggingface_hub","file":"huggingface_hub/_local_folder.py","lines":[451,451],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[761,761],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[777,777],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[914,921],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[994,994],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[1018,1018],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/_cryptography_rsa.py","lines":[54,54],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/_cryptography_rsa.py","lines":[112,112],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/_python_rsa.py","lines":[94,94],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/_python_rsa.py","lines":[162,162],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/es.py","lines":[98,98],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/es.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/llms/oci/common_utils.py","lines":[331,335],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/auth/litellm_license.py","lines":[192,200],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[155,158],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"redis","file":"redis/ocsp.py","lines":[25,44],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"botocore","file":"botocore/signers.py","lines":[376,379],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"botocore","file":"botocore/credentials.py","lines":[2540,2540],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"urllib3","file":"urllib3/contrib/pyopenssl.py","lines":[517,523],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,332],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/web_ws.py","lines":[338,338],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/httpchecksum.py","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/utils.py","lines":[3406,3406],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/credentials.py","lines":[858,858],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/credentials.py","lines":[2310,2310],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google-genai","file":"google/genai/_local_tokenizer_loader.py","lines":[167,167],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"httpx","file":"httpx/_auth.py","lines":[309,309],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub","file":"huggingface_hub/utils/sha.py","lines":[59,59],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"itsdangerous","file":"itsdangerous/signer.py","lines":[45,45],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"jinja2","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"jinja2","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"jinja2","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"protobuf","file":"google/protobuf/proto_builder.py","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"redis","file":"redis/commands/core.py","lines":[5480,5480],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"redis","file":"redis/commands/core.py","lines":[5551,5551],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[205,205],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websocket-client","file":"websocket/_handshake.py","lines":[200,200],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websockets","file":"websockets/utils.py","lines":[34,34],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/compat.py","lines":[146,146],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"fsspec","file":"fsspec/utils.py","lines":[321,321],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"fsspec","file":"fsspec/utils.py","lines":[324,324],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub","file":"huggingface_hub/hf_file_system.py","lines":[253,253],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"imageio","file":"imageio/plugins/_bsdf.py","lines":[644,644],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"imageio","file":"imageio/plugins/_bsdf.py","lines":[770,770],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm","file":"litellm/integrations/s3_v2.py","lines":[372,372],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm","file":"litellm/integrations/s3_v2.py","lines":[529,529],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[148,148],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"starlette","file":"starlette/responses.py","lines":[334,334],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"streamlit","file":"streamlit/util.py","lines":[84,84],"algorithm":"MD5","what":"hash","verdict":"unreachable"}
]}
```