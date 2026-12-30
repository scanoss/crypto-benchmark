I found 38 uses in the dependencies. Five are reachable from `app.launcher:main` and 33 are not. I checked reachability by reading the source and the application's imports and calls. I did not run anything.

**Reachable (5 uses)**
- `app.launcher:main` calls the `cli` entry `run_cli`. From there the application reaches these paths:
  - `edge_tts` opens a websocket through aiohttp. That runs the SHA-1 handshake check at `aiohttp/client.py:1357`.
  - `app/services/llm.py:220` imports `chatgpt_oauth`, which calls `jwt.decode(..., algorithms=["RS256"])` on an RSA public key built from a JWK. That runs the RSA key construction at `jwt/algorithms.py:675-678` and the RSA verify at `jwt/algorithms.py:688`.
  - `litellm.completion` imports litellm, which loads the cost map (`git_blob_id` SHA-1) and the tiktoken cache (`read_file_cached` SHA-1).
  - `faster_whisper` downloads through `huggingface_hub.snapshot_download`. `_short_hash` is a SHA-1 in the same download code. I only read part of that call chain, so this one is less certain.

**Unreachable (33 uses)**
- These include aiohttp server and digest auth, `requests` and `httpx` digest auth, redis OCSP and script SHA, and the litellm proxy, OCI and license code.
- They also include the google-auth signers, the unused PyJWT algorithms, botocore, Jinja2, protobuf, `websocket-client`, `websockets` and `itsdangerous`.
- They also include `starlette` `FileResponse`, which is only used by the HTTP API controllers that the CLI never imports. `fsspec`, the `ImageIO` BSDF writer and parts of `cryptography` are in the same group.

**Judgment calls**
- `main` starts the web UI with `subprocess.call([... "-m", "streamlit", "run", ...])`. That is a separate process, so I treated `streamlit/util.py:84` (MD5) as unreachable. If you count the spawned web UI as part of the application, that claim and anything else the web UI runs would flip to reachable.
- The PyJWT key-loading calls in `prepare_key` (`load_pem_private_key` and `load_pem_public_key`) sit in a function the application reaches. I left them out because the application passes an already-built key object, so those calls don't run.
- I listed the `cryptography` package's own Python wrappers only where they call a primitive directly. I did not enumerate its Rust-backed internals.
- The `botocore/signers.py` line that mentions SHA-1 is a docstring, so I left it out.

```json
{"claims": [
{"component":"aiohttp@3.14.5","file":"aiohttp/client.py","lines":[1357,1357],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[675,678],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"PyJWT@2.15.1","file":"jwt/algorithms.py","lines":[688,688],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"litellm@1.103.1","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"tiktoken@0.12.0","file":"tiktoken/load.py","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"huggingface_hub@1.8.0","file":"huggingface_hub/_local_folder.py","lines":[451,451],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"huggingface_hub@1.8.0","file":"huggingface_hub/utils/sha.py","lines":[59,59],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"huggingface_hub@1.8.0","file":"huggingface_hub/hf_file_system.py","lines":[253,253],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,332],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp@3.14.5","file":"aiohttp/web_ws.py","lines":[338,338],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websockets@16.0","file":"websockets/utils.py","lines":[34,34],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websocket-client@1.9.0","file":"websocket/_handshake.py","lines":[200,200],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"Jinja2@3.1.6","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"httpx@0.28.1","file":"httpx/_auth.py","lines":[309,309],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests@2.33.1","file":"requests/auth.py","lines":[148,148],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"requests@2.33.1","file":"requests/auth.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests@2.33.1","file":"requests/auth.py","lines":[205,205],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"streamlit@1.66.1","file":"streamlit/util.py","lines":[84,84],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"starlette@1.3.1","file":"starlette/responses.py","lines":[334,334],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"itsdangerous@2.2.0","file":"itsdangerous/signer.py","lines":[45,45],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"protobuf@5.29.6","file":"google/protobuf/proto_builder.py","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"redis@5.2.0","file":"redis/commands/core.py","lines":[5480,5480],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"redis@5.2.0","file":"redis/commands/core.py","lines":[5551,5551],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"redis@5.2.0","file":"redis/ocsp.py","lines":[136,136],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google-genai@2.11.0","file":"google/genai/_local_tokenizer_loader.py","lines":[167,167],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.103.1","file":"litellm/integrations/s3_v2.py","lines":[372,372],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.103.1","file":"litellm/integrations/s3_v2.py","lines":[529,529],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm@1.103.1","file":"litellm/llms/oci/common_utils.py","lines":[331,331],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm@1.103.1","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[155,158],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"litellm@1.103.1","file":"litellm/proxy/auth/litellm_license.py","lines":[192,192],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"botocore@1.43.121","file":"botocore/utils.py","lines":[3406,3406],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore@1.43.121","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"google-auth@2.55.2","file":"google/auth/crypt/_cryptography_rsa.py","lines":[112,112],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.2","file":"google/auth/crypt/_cryptography_rsa.py","lines":[54,54],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[98,98],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cryptography@50.0.2","file":"cryptography/x509/extensions.py","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```