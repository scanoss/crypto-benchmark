I traced reachability by hand from the app's imports and call sites. It's a partial audit, not an exhaustive one.

**What I checked.** `main()` either calls `cli.run_cli` or starts the Streamlit WebUI in a subprocess. I treated everything the CLI and WebUI import as reachable. I didn't trace the `cli.run_cli` path itself in detail.

**Left out.** I didn't list the Python-level code inside the `cryptography` package. I also didn't list calls that only name an algorithm in a lookup table (for example the `hashlib.md5` entries in the digest-auth tables).

**Reachable**
- **PyJWT, RSA:** `chatgpt_auth._verify_identity` (called from the WebUI's ChatGPT login) uses RS256. It builds an RSA public key from a JWK (`algorithms.py` 674-678) and verifies a PKCS1v15 signature (line 688).
- **aiohttp, SHA-1:** edge_tts opens a WebSocket with `session.ws_connect`, which computes SHA-1 for the handshake check (`client.py` 1357).
- **starlette, MD5:** the app returns a `FileResponse` in `controllers/v1/video.py`, and that sets an ETag using MD5 (`responses.py` 334).
- **streamlit, MD5:** the BLAKE2b fast hasher falls back to MD5 (`util.py` 84).
- **litellm, SHA-1:** `get_model_cost_map` computes a git blob ID at import time (`get_model_cost_map.py` 58).
- **tiktoken, SHA-1:** litellm calls `tiktoken.get_encoding`, which reaches the cache-key hash (`load.py` 52).
- **huggingface_hub, SHA-1:** faster-whisper calls `snapshot_download`, which reaches `_short_hash` (`_local_folder.py` 451). I didn't trace this chain closely, so it is the least certain claim here.

**Unreachable** (no call path found from the entry point)
- **PyJWT:** signing, EC, RSA-PSS and Ed25519 paths. The app only verifies RS256.
- **google-auth:** the RSA and ECDSA code. The app only uses `genai.Client`, not Vertex, and I didn't trace a path into it.
- **litellm:** the proxy, OCI, S3 and licence modules.
- **Digest auth:** aiohttp, httpx and requests.
- **Server-side websockets:** aiohttp `web_ws` and the `websockets` library. I assumed Streamlit's default server is Tornado, so `websockets` `accept_key` isn't reached. I didn't confirm that.
- **Others:** websocket-client, which only dashscope's TTS and ASR modules use. The app only uses `Generation`. Also jinja2, imageio, redis, protobuf, botocore, itsdangerous, fsspec and google-genai's tokenizer.

```json
{"claims": [
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[674,678],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[688,688],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"aiohttp","file":"aiohttp/client.py","lines":[1357,1357],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"starlette","file":"starlette/responses.py","lines":[334,334],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"streamlit","file":"streamlit/util.py","lines":[84,84],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"litellm","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"tiktoken","file":"tiktoken/load.py","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"huggingface_hub","file":"huggingface_hub/_local_folder.py","lines":[451,451],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[683,683],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[761,761],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[777,777],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[914,914],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[926,926],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[994,994],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[1018,1018],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/es.py","lines":[98,98],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/es.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/_cryptography_rsa.py","lines":[54,54],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/_cryptography_rsa.py","lines":[112,112],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/integrations/s3_v2.py","lines":[372,372],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm","file":"litellm/integrations/s3_v2.py","lines":[529,529],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[155,155],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"litellm","file":"litellm/llms/oci/common_utils.py","lines":[119,119],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/web_ws.py","lines":[338,338],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,332],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"httpx","file":"httpx/_auth.py","lines":[309,309],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[148,148],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[205,205],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websockets","file":"websockets/utils.py","lines":[34,34],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websocket-client","file":"websocket/_handshake.py","lines":[200,200],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"ImageIO","file":"imageio/plugins/_bsdf.py","lines":[644,644],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"ImageIO","file":"imageio/plugins/_bsdf.py","lines":[770,770],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"redis","file":"redis/commands/core.py","lines":[5480,5480],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"redis","file":"redis/commands/core.py","lines":[5551,5551],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"protobuf","file":"google/protobuf/proto_builder.py","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/utils.py","lines":[3406,3406],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/credentials.py","lines":[858,858],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"itsdangerous","file":"itsdangerous/signer.py","lines":[45,45],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"fsspec","file":"fsspec/utils.py","lines":[321,321],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"google-genai","file":"google/genai/_local_tokenizer_loader.py","lines":[167,167],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```