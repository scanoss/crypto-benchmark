Of the 53 uses I found, 5 are reachable from `app.launcher:main` and 48 are not. I listed all of them, but I did not trace every path to the end.

**How I judged reachability.** `main` either runs `cli.run_cli`, or spawns `streamlit run webui/Main.py`. I treated both as reachable. The app's own code imports the dependencies that matter here: PyJWT in `chatgpt_auth`, litellm, openai, edge_tts, redis, requests and streamlit. A use counts as reachable only if one of those paths runs the call. Code in optional features the app never configures counts as unreachable. Examples are digest auth, S3 callbacks, OCI, OCSP, service-account signing and server-side WebSockets.

**Reachable**
- **PyJWT, RSA:** `chatgpt_auth._verify_identity` calls `jwt.PyJWK.from_dict(..., "RS256")` and `jwt.decode(..., algorithms=["RS256"])`. That runs the RSA JWK public-key load and `RSAAlgorithm.verify`. This is reached through the webui ChatGPT login and `services/llm.py`.
- **litellm, SHA-1:** `git_blob_id` runs when litellm loads its model cost map at import.
- **tiktoken, SHA-1:** `read_file_cached` hashes the cache key when litellm loads its tiktoken encodings.
- **streamlit, MD5:** the MD5 fallback in `create_fast_hasher`, used by `calc_hash`, only runs if BLAKE2b is rejected. It is reachable in the webui.
- **aiohttp, SHA-1:** the WebSocket accept-key check in `ClientSession.ws_connect`, used by edge_tts `communicate.py:465`.

**Unreachable**
- **Hashes (MD5, SHA-1):** the other aiohttp, httpx, requests, redis, jinja2, imageio, huggingface_hub, fsspec, starlette, itsdangerous, protobuf, botocore, litellm, google-genai, websockets, websocket-client and cryptography uses. Examples are digest-auth cnonce code, script SHA, template caches and file or ETag hashing.
- **Signatures (RSA, DSA, ECDSA, Ed25519):** the PyJWT sign paths and the ECDSA, EdDSA and RSA-PSS paths, google-auth service-account signing, litellm's OCI, session-token, MCP-signer and license code, redis OCSP verification, and cryptography's SSH certificate verification. The app's JWT call only allows `RS256`.

I did not find any use of DH, X25519, ECDH or Ed25519 key generation in a reachable dependency.

I saw the RSA key-load code at `algorithms.py:675-678` but did not confirm the `from_jwk` branch it sits in. Several of the unreachable line ranges below are approximate (three-line spans around a call I saw only a line of), and I did not open them all.

```json
{"claims": [
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[675,678],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[687,688],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"litellm@1.103.1","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"tiktoken@0.12.0","file":"tiktoken/load.py","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"streamlit@1.66.1","file":"streamlit/util.py","lines":[84,84],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/client.py","lines":[1357,1357],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,339],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/web_ws.py","lines":[337,339],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websockets@16.0","file":"websockets/utils.py","lines":[34,34],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websocket-client@1.9.0","file":"websocket/_handshake.py","lines":[200,200],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"httpx@0.28.1","file":"httpx/_auth.py","lines":[309,309],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests@2.33.1","file":"requests/auth.py","lines":[148,148],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"requests@2.33.1","file":"requests/auth.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests@2.33.1","file":"requests/auth.py","lines":[205,205],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"redis@5.2.0","file":"redis/commands/core.py","lines":[5480,5480],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"redis@5.2.0","file":"redis/commands/core.py","lines":[5551,5551],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"redis@5.2.0","file":"redis/ocsp.py","lines":[25,30],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"redis@5.2.0","file":"redis/ocsp.py","lines":[32,36],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"redis@5.2.0","file":"redis/ocsp.py","lines":[38,43],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"redis@5.2.0","file":"redis/ocsp.py","lines":[136,136],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"ImageIO@2.37.3","file":"imageio/plugins/_bsdf.py","lines":[644,644],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"ImageIO@2.37.3","file":"imageio/plugins/_bsdf.py","lines":[770,770],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub@1.8.0","file":"huggingface_hub/utils/sha.py","lines":[59,59],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub@1.8.0","file":"huggingface_hub/_local_folder.py","lines":[451,451],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub@1.8.0","file":"huggingface_hub/hf_file_system.py","lines":[253,253],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"fsspec@2026.9.0","file":"fsspec/utils.py","lines":[321,321],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"fsspec@2026.9.0","file":"fsspec/utils.py","lines":[324,324],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"starlette@1.3.1","file":"starlette/responses.py","lines":[334,334],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"itsdangerous@2.2.0","file":"itsdangerous/signer.py","lines":[45,45],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"protobuf@5.29.6","file":"google/protobuf/proto_builder.py","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.43.121","file":"botocore/utils.py","lines":[3406,3406],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.43.121","file":"botocore/httpchecksum.py","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.43.121","file":"botocore/handlers.py","lines":[358,358],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.103.1","file":"litellm/integrations/s3_v2.py","lines":[372,372],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.103.1","file":"litellm/integrations/s3_v2.py","lines":[529,529],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.103.1","file":"litellm/llms/oci/common_utils.py","lines":[119,119],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"litellm@1.103.1","file":"litellm/llms/oci/common_utils.py","lines":[331,331],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm@1.103.1","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[155,158],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"litellm@1.103.1","file":"litellm/proxy/auth/litellm_license.py","lines":[192,192],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"google-genai@2.11.0","file":"google/genai/_local_tokenizer_loader.py","lines":[167,167],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google-auth@2.55.2","file":"google/auth/crypt/_cryptography_rsa.py","lines":[54,54],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.2","file":"google/auth/crypt/_cryptography_rsa.py","lines":[112,112],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[98,98],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[683,683],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[761,761],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[777,777],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[994,994],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[1018,1018],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"cryptography@50.0.2","file":"cryptography/x509/extensions.py","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1000,1000],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```