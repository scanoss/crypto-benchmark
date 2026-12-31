Most of the cryptographic uses in the dependencies are not reachable from `app.launcher:main`. I found four that are. I traced these by reading source and call sites. The inventory's reachability labels are only a second check, and many of them read "unknown".

**How `main` reaches code**
- `main` takes one of two paths.
- The `cli` path imports `cli.run_cli`. From there the call goes through `app.services.task`, then `llm`, then `litellm.completion` or `chatgpt_oauth`.
- The `webui` path launches `streamlit run webui/Main.py` as a subprocess. I counted Streamlit as reachable on that path, but it runs in a separate process.
- `main.py` and `asgi.py` are not called from `main`. That makes the server-side code in `starlette`, `aiohttp.web_ws` and the like unreachable.

**Reachable**
- **PyJWT, RSA verify (RS256).** `chatgpt_auth._verify_identity` calls `jwt.decode(...)` and `jwt.PyJWK.from_dict(key, algorithm="RS256")`. That is reached via `llm.py:220` and `chatgpt_oauth`. The calls end in `RSAAlgorithm.prepare_key`/`verify` in `jwt/algorithms.py` (lines 671-675 and 688).
- **SHA-1 in tiktoken (`tiktoken/load.py:52`).** Importing litellm runs `default_encoding`, which calls `tiktoken.get_encoding`. That reaches the cache-key hash.
- **SHA-1 in litellm (`get_model_cost_map.py:58`).** `git_blob_id` is called when litellm loads its local cost map.
- **MD5 in Streamlit (`streamlit/util.py:84`).** This is the hash behind Streamlit's caching, on the `webui` path.

**Unreachable**
- **Everything else.** I found no call path from the entry point for these:
  - the `aiohttp`, `botocore`, `requests`, `httpx`, `jinja2` and `itsdangerous` hashes;
  - `redis`, `protobuf`, `google-genai`, `websockets` and `websocket-client`;
  - `huggingface_hub`, `imageio` and `fsspec`;
  - the `litellm` S3, OCI and proxy modules;
  - `google-auth` signing, since the app only builds `genai.Client` with its default settings;
  - the PyJWT signing and ECDSA/PSS paths;
  - `cryptography`'s `x509/extensions.py` and `ssh.py`.
- **`cryptography/hazmat/_oid.py` (lines 133-153).** These lines build `hashes.MD5()` and `hashes.SHA1()` objects in a module-level table. I treated them as constants, not uses, so they are not claimed.
- **Gaps in the search.** I did not exhaustively search `cryptography`'s own Python files for calls. I also did not check the `urllib3` and `onnxruntime` inventory entries. The "unreachable" verdicts for the rest are judgments from import and call-site reading, not full call-graph proofs.

```json
{"claims": [
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[671,675],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[687,692],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[683,684],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[761,761],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[777,777],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[914,921],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"PyJWT","file":"jwt/algorithms.py","lines":[926,934],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"tiktoken","file":"tiktoken/load.py","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"litellm","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"streamlit","file":"streamlit/util.py","lines":[84,84],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"litellm","file":"litellm/integrations/s3_v2.py","lines":[372,372],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm","file":"litellm/integrations/s3_v2.py","lines":[529,529],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm","file":"litellm/llms/oci/common_utils.py","lines":[119,122],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"litellm","file":"litellm/llms/oci/common_utils.py","lines":[331,335],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/_experimental/mcp_server/oauth_identity_binding.py","lines":[145,152],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/_experimental/mcp_server/outbound_credentials/session_token.py","lines":[422,427],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/auth/litellm_license.py","lines":[192,200],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[155,158],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/es.py","lines":[98,98],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/es.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/_cryptography_rsa.py","lines":[54,54],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/_cryptography_rsa.py","lines":[112,112],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"redis","file":"redis/ocsp.py","lines":[36,46],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"redis","file":"redis/ocsp.py","lines":[136,136],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"redis","file":"redis/commands/core.py","lines":[5480,5480],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"redis","file":"redis/commands/core.py","lines":[5551,5551],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/x509/extensions.py","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1000,1000],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/client.py","lines":[1357,1357],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,332],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/web_ws.py","lines":[338,338],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/httpchecksum.py","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/utils.py","lines":[3406,3406],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/credentials.py","lines":[858,858],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/credentials.py","lines":[2310,2310],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[148,148],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[205,205],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"httpx","file":"httpx/_auth.py","lines":[309,309],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"ImageIO","file":"imageio/plugins/_bsdf.py","lines":[644,644],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"ImageIO","file":"imageio/plugins/_bsdf.py","lines":[770,770],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"starlette","file":"starlette/responses.py","lines":[334,334],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"fsspec","file":"fsspec/utils.py","lines":[321,321],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"fsspec","file":"fsspec/utils.py","lines":[324,324],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub","file":"huggingface_hub/_local_folder.py","lines":[451,451],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websockets","file":"websockets/utils.py","lines":[34,34],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websocket-client","file":"websocket/_handshake.py","lines":[200,200],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"itsdangerous","file":"itsdangerous/signer.py","lines":[45,45],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"protobuf","file":"google/protobuf/proto_builder.py","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google-genai","file":"google/genai/_local_tokenizer_loader.py","lines":[167,167],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```