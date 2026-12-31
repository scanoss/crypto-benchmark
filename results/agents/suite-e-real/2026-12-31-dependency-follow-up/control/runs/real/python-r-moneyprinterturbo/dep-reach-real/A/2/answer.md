I traced the application's call paths from `app.launcher:main` into its dependencies. The list below is not exhaustive. I did not check all of `cryptography`, `pyasn1`, `setuptools`, or the rest of `botocore`, `google-auth` and `litellm`.

**How I judged reachability.** `main` has two branches.
- **`cli` branch.** It calls `cli.run_cli`, which reaches the task, voice and LLM code. That code calls `litellm`, `openai`, `edge_tts`, `faster_whisper`, `requests` and the ChatGPT OAuth service. I treated these as call paths.
- **`webui` branch.** It only starts `streamlit run` in a child process via `subprocess.call`. I did not count that as a call path, so `streamlit` is unreachable.

**Reachable**
- `PyJWT` `algorithms.py:688` — RS256 verification (RSA with PKCS#1 v1.5). `chatgpt_auth._verify_identity` calls `jwt.decode(..., algorithms=["RS256"])`. `llm.py` imports it on the `openai_chatgpt` adapter path, and it is also reached from the credentials refresh.
- `PyJWT` `algorithms.py:675-678` — builds the RSA public key from a JWK. It is reached through `jwt.PyJWK.from_dict(key, algorithm="RS256")`.
- `aiohttp` `client.py:1357` — SHA-1 in the WebSocket handshake. `edge_tts` calls `session.ws_connect` in `communicate.py:465`.
- `tiktoken` `load.py:52` — SHA-1 for the cache key. `litellm` imports `default_encoding`, which calls `tiktoken.get_encoding("cl100k_base")`.
- `litellm` `get_model_cost_map.py:58` — SHA-1 git blob id. It runs when `litellm/__init__.py` loads the model cost map at import.

**Unreachable.** The application never calls these.
- `requests` `auth.py:148` (MD5), `156` and `205` (SHA-1) — digest auth only, and the app never uses `HTTPDigestAuth`.
- `httpx` `_auth.py:309` — SHA-1 in `DigestAuth`, which is not used.
- `aiohttp` `client_middleware_digest_auth.py:332-338` — digest middleware, not used.
- `aiohttp` `web_ws.py:337-339` — server-side WebSocket, and the CLI path runs no server.
- `starlette` `responses.py:334` — MD5 etag in `FileResponse`, which only runs in the server.
- `PyJWT` `algorithms.py`:
  - `683`: RSA sign.
  - `761`, `777`: ECDSA sign and verify.
  - `1018`: Ed25519 verify.
  - `1104`, `1109`: Ed25519 key creation from raw bytes.
  - `926`: RSA-PSS verify.
  None of these are reached, because the app only uses RS256 verification.
- `redis` `core.py:5480`, `5551` — SHA-1 in `Script`; the app never registers scripts.
- `redis` `ocsp.py:25-29`, `37-40` and `136` — RSA and ECDSA OCSP verification and SHA-1. OCSP is not enabled.
- `huggingface_hub` `sha.py:59`, `_local_folder.py:451` and `hf_file_system.py:253`. These are the upload, `local_dir` and filesystem paths. `faster_whisper` downloads through the cache path instead.
- `litellm`:
  - `s3_v2.py:372`, `529`: MD5.
  - `oci/common_utils.py:119`, `332-336`: RSA key load and sign.
  - `session_token.py:148`, `174`, `201`: RSA key loads.
  - `litellm_license.py:52`: public-key load.
  - `mcp_jwt_signer.py:150`, `155`: RSA key load and generation.
  - Each of these sits in `litellm` proxy, S3, OCI or MCP code, which the adapter never calls.
- `Jinja2` `bccache.py:156`, `165` and `loaders.py:661` — SHA-1 in the bytecode cache and module loader, neither configured.
- `ImageIO` `_bsdf.py:644`, `770` — MD5, in a plugin that `moviepy` does not use.
- `streamlit` `util.py:84` — MD5; it is only imported inside the `webui` subprocess.
- `google-auth` — not reached, because `genai.Client` is created with an API key.
  - `es.py:98`, `170`: ECDSA verify and sign.
  - `es.py:127`, `199`: key loads.
  - `_cryptography_rsa.py:54`, `112`: RSA verify and sign.
  - `_cryptography_rsa.py:83`, `133`: key loads.
  - `_python_rsa.py:94`, `162`: RSA verify and sign.
- `google-genai` `_local_tokenizer_loader.py:167` — SHA-1, in local-tokenizer code the app does not call.
- `protobuf` `proto_builder.py:68` — SHA-1; nothing calls it.
- `websockets` `utils.py:34` and `websocket-client` `_handshake.py:200` — SHA-1 in handshake code that no path reaches.
- `itsdangerous` `signer.py:45` — SHA-1 for signed cookies, which the CLI path does not use.
- `botocore` `auth.py:915` (HMAC-SHA-1), `compat.py:146` and `162` (MD5), `httpchecksum.py:169` (SHA-1), `credentials.py:858` and `2310` (SHA-1), `utils.py:3406` (SHA-1). The app does not use AWS.

```json
{"claims": [
{"component": "PyJWT", "file": "jwt/algorithms.py", "lines": [688, 688], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "PyJWT", "file": "jwt/algorithms.py", "lines": [675, 678], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "aiohttp", "file": "aiohttp/client.py", "lines": [1357, 1357], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "tiktoken", "file": "tiktoken/load.py", "lines": [52, 52], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "litellm", "file": "litellm/litellm_core_utils/get_model_cost_map.py", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "PyJWT", "file": "jwt/algorithms.py", "lines": [683, 683], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT", "file": "jwt/algorithms.py", "lines": [761, 761], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT", "file": "jwt/algorithms.py", "lines": [777, 777], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT", "file": "jwt/algorithms.py", "lines": [926, 926], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT", "file": "jwt/algorithms.py", "lines": [1018, 1018], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT", "file": "jwt/algorithms.py", "lines": [1104, 1104], "algorithm": "Ed25519", "what": "key", "verdict": "unreachable"},
{"component": "PyJWT", "file": "jwt/algorithms.py", "lines": [1109, 1109], "algorithm": "Ed25519", "what": "key", "verdict": "unreachable"},
{"component": "requests", "file": "requests/auth.py", "lines": [148, 148], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "requests", "file": "requests/auth.py", "lines": [156, 156], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "requests", "file": "requests/auth.py", "lines": [205, 205], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "httpx", "file": "httpx/_auth.py", "lines": [309, 309], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "aiohttp", "file": "aiohttp/client_middleware_digest_auth.py", "lines": [331, 338], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "aiohttp", "file": "aiohttp/web_ws.py", "lines": [337, 339], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "starlette", "file": "starlette/responses.py", "lines": [334, 334], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "redis", "file": "redis/commands/core.py", "lines": [5480, 5480], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "redis", "file": "redis/commands/core.py", "lines": [5551, 5551], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "redis", "file": "redis/ocsp.py", "lines": [25, 30], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "redis", "file": "redis/ocsp.py", "lines": [37, 41], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "redis", "file": "redis/ocsp.py", "lines": [136, 138], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "huggingface_hub", "file": "huggingface_hub/utils/sha.py", "lines": [59, 59], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "huggingface_hub", "file": "huggingface_hub/_local_folder.py", "lines": [451, 451], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "huggingface_hub", "file": "huggingface_hub/hf_file_system.py", "lines": [253, 253], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "litellm", "file": "litellm/integrations/s3_v2.py", "lines": [372, 372], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "litellm", "file": "litellm/integrations/s3_v2.py", "lines": [529, 529], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "litellm", "file": "litellm/llms/oci/common_utils.py", "lines": [119, 121], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "litellm", "file": "litellm/llms/oci/common_utils.py", "lines": [332, 336], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "litellm", "file": "litellm/proxy/_experimental/mcp_server/outbound_credentials/session_token.py", "lines": [148, 148], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "litellm", "file": "litellm/proxy/_experimental/mcp_server/outbound_credentials/session_token.py", "lines": [174, 174], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "litellm", "file": "litellm/proxy/_experimental/mcp_server/outbound_credentials/session_token.py", "lines": [201, 201], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "litellm", "file": "litellm/proxy/auth/litellm_license.py", "lines": [52, 52], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "litellm", "file": "litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py", "lines": [150, 150], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "litellm", "file": "litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py", "lines": [155, 158], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "Jinja2", "file": "jinja2/bccache.py", "lines": [156, 156], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "Jinja2", "file": "jinja2/bccache.py", "lines": [165, 165], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "Jinja2", "file": "jinja2/loaders.py", "lines": [661, 661], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "ImageIO", "file": "imageio/plugins/_bsdf.py", "lines": [644, 644], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "ImageIO", "file": "imageio/plugins/_bsdf.py", "lines": [770, 770], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "streamlit", "file": "streamlit/util.py", "lines": [84, 84], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "google-auth", "file": "google/auth/crypt/es.py", "lines": [98, 98], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "google-auth", "file": "google/auth/crypt/es.py", "lines": [170, 170], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "google-auth", "file": "google/auth/crypt/es.py", "lines": [127, 127], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "google-auth", "file": "google/auth/crypt/es.py", "lines": [199, 201], "algorithm": "ECDSA", "what": "key", "verdict": "unreachable"},
{"component": "google-auth", "file": "google/auth/crypt/_cryptography_rsa.py", "lines": [54, 54], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "google-auth", "file": "google/auth/crypt/_cryptography_rsa.py", "lines": [112, 112], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "google-auth", "file": "google/auth/crypt/_cryptography_rsa.py", "lines": [83, 83], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "google-auth", "file": "google/auth/crypt/_cryptography_rsa.py", "lines": [133, 135], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "google-auth", "file": "google/auth/crypt/_python_rsa.py", "lines": [94, 94], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "google-auth", "file": "google/auth/crypt/_python_rsa.py", "lines": [162, 162], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "google-genai", "file": "google/genai/_local_tokenizer_loader.py", "lines": [167, 167], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "protobuf", "file": "google/protobuf/proto_builder.py", "lines": [68, 68], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "websockets", "file": "websockets/utils.py", "lines": [34, 34], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "websocket-client", "file": "websocket/_handshake.py", "lines": [200, 200], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "itsdangerous", "file": "itsdangerous/signer.py", "lines": [45, 45], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "botocore", "file": "botocore/auth.py", "lines": [915, 915], "algorithm": "SHA-1", "what": "mac", "verdict": "unreachable"},
{"component": "botocore", "file": "botocore/compat.py", "lines": [146, 146], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "botocore", "file": "botocore/compat.py", "lines": [162, 162], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "botocore", "file": "botocore/httpchecksum.py", "lines": [169, 169], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "botocore", "file": "botocore/credentials.py", "lines": [858, 858], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "botocore", "file": "botocore/credentials.py", "lines": [2310, 2310], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "botocore", "file": "botocore/utils.py", "lines": [3406, 3406], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```