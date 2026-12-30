Only some of the RSA, EC, DSA, MD5 and SHA-1 uses in the dependencies are reachable from `app.launcher:main`. The `cli` subcommand leads to them. The `webui` subcommand does not, because it only starts a Streamlit subprocess.

**How I traced it**
- The CLI path runs `cli.run_cli`, then `app.services.task`, then `llm.generate_*`.
- That reaches the litellm adapter, the Gemini adapter and `chatgpt_oauth`.
- I confirmed this chain in the app source.
- I took the scanner's own call chains for the google-auth, cryptography `_oid.py` and litellm uses. The scanner marked these "reachable". The google-auth and `_oid.py` chains run through `google.genai.client.Client`.
- I did not build a full call graph. Where the scanner said "unknown", I judged each case from how the app uses the library. Those calls are the least certain ones.

**Reachable**
- **PyJWT RSA verify:** `chatgpt_auth._verify_identity` calls `jwt.decode` with RS256, which reaches `jwt/algorithms.py:688` (RSA PKCS#1 v1.5 verify). The chain is `llm` → `chatgpt_oauth` → `auth.credentials` → `_verify_identity`.
- **google-auth:** `_cryptography_rsa.py:34` and `es.py:37` build `PKCS1v15()` when the Gemini client loads default credentials.
- **cryptography `_oid.py`:** lines 133 (MD5) and 134, 135, 144 and 153 (SHA-1) instantiate the hashes at import time. The scanner marks these reachable through the same Gemini path. They are table entries rather than operations, so they are the weakest claims.
- **litellm `get_model_cost_map.py:58`:** SHA-1 git blob id.
- **tiktoken `load.py:52`:** SHA-1 cache key. This is my own judgement. litellm loads its bundled tiktoken encoding when it is imported.

**Unreachable**
- **PyJWT:** RS256 is the only algorithm the app uses. The RSA sign (683), PSS sign and verify (914–934) and ECDSA sign and verify (761, 777) are never called.
- **cryptography internals:** the SSH certificate code, RSA key generation, DSA, X25519 and Ed25519 are not called. The Rust backend entries are not listed.
- **google-auth:** `es.py:98` and `es.py:170` (ECDSA verify and sign) and `_python_rsa.py:94` and `:162` (RSA verify and sign) are not called.
- **litellm:** the OCI signer, license check, MCP JWT signer, OAuth binding and the S3 MD5 uses are proxy or integration code the CLI does not reach.
- **redis:** the OCSP verify code and the script SHA-1 are not called. The app uses plain `redis` calls only.
- **requests:** the digest-auth MD5 and SHA-1 are not called.
- **Streamlit:** the MD5 at `streamlit/util.py:84` runs only in the WebUI subprocess. I did not count it, although the scanner marked it reachable.
- **Other hashes:** I treated the remaining MD5 and SHA-1 uses as unreachable. They are in aiohttp, botocore, jinja2, itsdangerous, protobuf, fsspec, imageio, huggingface_hub, httpx, websocket-client, websockets, starlette and google-genai.

```json
{"claims": [
{"component":"pkg:pypi/pyjwt@2.15.1","file":"jwt/algorithms.py","lines":[688,688],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"pkg:pypi/pyjwt@2.15.1","file":"jwt/algorithms.py","lines":[683,683],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/pyjwt@2.15.1","file":"jwt/algorithms.py","lines":[914,921],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/pyjwt@2.15.1","file":"jwt/algorithms.py","lines":[926,934],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/pyjwt@2.15.1","file":"jwt/algorithms.py","lines":[761,761],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/pyjwt@2.15.1","file":"jwt/algorithms.py","lines":[777,777],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/_cryptography_rsa.py","lines":[34,34],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[37,37],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[98,98],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/_python_rsa.py","lines":[94,94],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/_python_rsa.py","lines":[162,162],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[133,133],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[134,134],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[135,135],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[144,144],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[153,153],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[994,996],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1000,1000],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1006,1011],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1584,1584],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1602,1604],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/x509/extensions.py","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/tiktoken@0.12.0","file":"tiktoken/load.py","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/llms/oci/common_utils.py","lines":[331,335],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/proxy/auth/litellm_license.py","lines":[192,200],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[155,158],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/proxy/_experimental/mcp_server/outbound_credentials/session_token.py","lines":[422,427],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/proxy/_experimental/mcp_server/oauth_identity_binding.py","lines":[145,152],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/integrations/s3_v2.py","lines":[372,372],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/integrations/s3_v2.py","lines":[529,529],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/redis@5.2.0","file":"redis/ocsp.py","lines":[25,30],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/redis@5.2.0","file":"redis/ocsp.py","lines":[38,42],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/redis@5.2.0","file":"redis/ocsp.py","lines":[136,136],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/redis@5.2.0","file":"redis/commands/core.py","lines":[5480,5480],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/redis@5.2.0","file":"redis/commands/core.py","lines":[5551,5551],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.33.1","file":"requests/auth.py","lines":[148,148],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.33.1","file":"requests/auth.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.33.1","file":"requests/auth.py","lines":[205,205],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/compat.py","lines":[146,146],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/auth.py","lines":[914,916],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/credentials.py","lines":[858,858],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/credentials.py","lines":[2310,2310],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/httpchecksum.py","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/utils.py","lines":[3406,3406],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/aiohttp@3.14.5","file":"aiohttp/client.py","lines":[1357,1357],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/aiohttp@3.14.5","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,341],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/aiohttp@3.14.5","file":"aiohttp/web_ws.py","lines":[338,338],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/fsspec@2026.9.0","file":"fsspec/utils.py","lines":[321,321],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/fsspec@2026.9.0","file":"fsspec/utils.py","lines":[324,324],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/imageio@2.37.3","file":"imageio/plugins/_bsdf.py","lines":[644,644],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/imageio@2.37.3","file":"imageio/plugins/_bsdf.py","lines":[770,770],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/starlette@1.3.1","file":"starlette/responses.py","lines":[334,334],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/streamlit@1.66.1","file":"streamlit/util.py","lines":[84,84],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/google-genai@2.11.0","file":"google/genai/_local_tokenizer_loader.py","lines":[167,167],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/httpx@0.28.1","file":"httpx/_auth.py","lines":[309,309],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/huggingface-hub@1.8.0","file":"huggingface_hub/_local_folder.py","lines":[451,451],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/itsdangerous@2.2.0","file":"itsdangerous/signer.py","lines":[45,45],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/protobuf@5.29.6","file":"google/protobuf/proto_builder.py","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/websocket-client@1.9.0","file":"websocket/_handshake.py","lines":[200,200],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/websockets@16.0","file":"websockets/utils.py","lines":[34,34],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```