Of the RSA, MD5 and SHA-1 uses I found in the dependencies, five are reachable from `app.launcher:main` and the rest are not. I found no DSA, ECDH, X25519 or Ed25519 call that the application reaches.

**How I judged reachability**
- I counted only the `cli` branch of `main` as reachable. The `webui` branch starts Streamlit with `subprocess.call`, so there is no Python call path into `webui/Main.py`.
- I did not count Streamlit's MD5 in `streamlit/util.py:84` or the FastAPI/Starlette MD5 in `starlette/responses.py:334`. Both are reached only through the web UI or the ASGI app.
- The CLI path is `cli.run_cli`, then `tm.start`, then the LLM generation step. From there the LiteLLM adapter does `import litellm` and `litellm.completion`. The subscription adapter calls `chatgpt_oauth.generate_text`, then `auth.credentials`, then `_verify_identity`, then `jwt.decode`.
- I did not exhaustively check every candidate. I marked the botocore, Jinja2, protobuf and similar uses unreachable because the application never imports or calls those code paths. Treat those as less certain than the reachable ones.

**Reachable**
- **PyJWT, RSA with SHA-256:** `jwt.decode` and `PyJWK.from_dict` verify the RS256 ChatGPT identity token. The calls that run are RSA public-key construction from the JWK (`algorithms.py` 675–678) and the PKCS#1 v1.5 verify (`algorithms.py` 688).
- **tiktoken, SHA-1:** `load.py:52` hashes the cache file name. It runs when `import litellm` loads the `cl100k_base` encoding.
- **litellm, SHA-1:** `get_model_cost_map.py:58` computes a git blob id of the local model-price file. `litellm/__init__.py` loads that file at import.
- **aiohttp, SHA-1:** `client.py:1357` checks the WebSocket accept key. `edge_tts` calls `ws_connect`, which reaches it.

**Unreachable**
- **PyJWT:** RSA sign (683), PEM/SSH key loading (544/548/555), RSA private-key parse (672), ECDSA (761, 777), EC key construction from JWK (896, 906), RSA-PSS (914, 926) and Ed25519 (994, 1018).
- **cryptography:** RSA key generation (`rsa.py:170`), DSA key generation (`dsa.py:179`), Ed25519 key load (`ssh.py:553`), SSH certificate verify (984–1008) and SSH certificate sign (1577–1606).
- **google-auth:** RSA verify (`_cryptography_rsa.py:54`) and sign (112), `ec.ECDSA` verify (`es.py:98`) and sign (170), and the `python-rsa` sign (`_python_rsa.py:162`).
- **litellm:**
  - OCI RSA signing (`oci/common_utils.py:333`).
  - Key load and generation in the MCP JWT signer (`mcp_jwt_signer.py:150` and the generation call at about line 153; I did not read those lines).
  - S3 MD5 (`s3_v2.py:372, 529`).
- **aiohttp:** digest-auth SHA-1 (`client_middleware_digest_auth.py:332`) and the server-side WebSocket accept key (`web_ws.py:338`).
- **httpx:** `_auth.py:309`.
- **requests:** `auth.py:148, 156, 205`.
- **websockets:** `utils.py:34`.
- **websocket-client:** `_handshake.py:200`.
- **huggingface_hub:** `_local_folder.py:451`.
- **Jinja2:** `bccache.py:156, 165` and `loaders.py:661`.
- **ImageIO:** `_bsdf.py:644, 770`.
- **redis:** `core.py:5480, 5551` and the OCSP SHA-1 at `ocsp.py:136`.
- **google-genai:** `_local_tokenizer_loader.py:167`.
- **protobuf:** `proto_builder.py:68`.
- **botocore:** MD5 in `utils.py:3285, 3292` and `handlers.py:358`. SHA-1 in `utils.py:3406`, `credentials.py:858, 2310`, and the HMAC-SHA1 in `auth.py:915`.
- **itsdangerous:** SHA-1 in `signer.py:45`.
- **fsspec:** MD5 in `utils.py:321, 324`.

```json
{"claims": [
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[675,678],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[688,688],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"tiktoken","file":"tiktoken/load.py","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"litellm","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"aiohttp","file":"aiohttp/client.py","lines":[1357,1357],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[683,683],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[544,555],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[672,672],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[761,761],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[777,777],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[896,896],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[906,906],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[914,914],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[926,926],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[994,994],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[1018,1018],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/asymmetric/rsa.py","lines":[170,170],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/asymmetric/dsa.py","lines":[179,179],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[553,553],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[983,986],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[994,996],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1006,1011],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1577,1577],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1584,1584],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1602,1604],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/_cryptography_rsa.py","lines":[54,54],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/_cryptography_rsa.py","lines":[112,112],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/es.py","lines":[98,98],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/es.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/_python_rsa.py","lines":[162,162],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/llms/oci/common_utils.py","lines":[333,333],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/integrations/s3_v2.py","lines":[372,372],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm","file":"litellm/integrations/s3_v2.py","lines":[529,529],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,332],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/web_ws.py","lines":[338,338],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"httpx","file":"httpx/_auth.py","lines":[309,309],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[148,148],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[205,205],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websockets","file":"websockets/utils.py","lines":[34,34],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websocket-client","file":"websocket/_handshake.py","lines":[200,200],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub","file":"huggingface_hub/_local_folder.py","lines":[451,451],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"ImageIO","file":"imageio/plugins/_bsdf.py","lines":[644,644],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"ImageIO","file":"imageio/plugins/_bsdf.py","lines":[770,770],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"redis","file":"redis/commands/core.py","lines":[5480,5480],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"redis","file":"redis/commands/core.py","lines":[5551,5551],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"redis","file":"redis/ocsp.py","lines":[136,138],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google-genai","file":"google/genai/_local_tokenizer_loader.py","lines":[167,167],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"protobuf","file":"google/protobuf/proto_builder.py","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/utils.py","lines":[3285,3285],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/utils.py","lines":[3292,3292],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/utils.py","lines":[3406,3406],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/handlers.py","lines":[358,358],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/credentials.py","lines":[858,858],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/credentials.py","lines":[2310,2310],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"itsdangerous","file":"itsdangerous/signer.py","lines":[45,45],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"fsspec","file":"fsspec/utils.py","lines":[321,321],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"fsspec","file":"fsspec/utils.py","lines":[324,324],"algorithm":"MD5","what":"hash","verdict":"unreachable"}
]}
```