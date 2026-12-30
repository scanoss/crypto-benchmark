I traced one reachable path to PyJWT and two likely reachable paths (tiktoken and litellm). The other claims below are unreachable by my reading. I did not build a full call graph, so I judged the rest by import and caller checks, and the list is not exhaustive. It leaves out the `cryptography` package's own wrappers, the `litellm` proxy and integration modules beyond the few listed, and the vendored copies inside `setuptools`.

**Assumption:** I treated `main()` as reaching only the `cli` branch. The `webui` branch starts Streamlit with `subprocess.call`, which is a separate process. So I marked the uses only the web UI would reach (Streamlit, Starlette) as unreachable.

**Reachable**
- **PyJWT, RSA:** The path is `cli` → `llm.generate` → `chatgpt_oauth` → `chatgpt_auth.credentials` → `_verify_identity` → `jwt.decode` and `PyJWK.from_dict(..., "RS256")`.
  - `algorithms.py` 675–678 builds the RSA public key from the JWK.
  - `algorithms.py` 688 verifies the RS256 signature.
- **tiktoken, SHA-1** (`load.py:52`): `litellm` is imported by the `litellm` adapter and sets a tokenizer cache directory. That makes `read_file_cached` hash the blob path. This is a likely path that I did not trace to the end.
- **litellm, SHA-1** (`get_model_cost_map.py:58`): `git_blob_id` hashes the local model-cost map. I did not confirm that `litellm`'s import actually calls it.

**Unreachable** (no call path from `main`)
- PyJWT's RSA signing, ECDSA signing and verifying, and Ed25519 handling.
- `google-auth` RSA and ECDSA signing, verifying and key loading.
- SHA-1 and MD5 uses in `aiohttp`, `websockets`, `websocket-client`, `ImageIO`, `huggingface_hub`, `Jinja2`, `httpx`, `requests` digest auth, `itsdangerous`, `botocore`, `redis`, `protobuf`, `google-genai`, `cryptography`, `starlette` and `streamlit`.
- RSA in `litellm`'s OCI, session-token and licence modules.
- RSA in `redis`'s OCSP module.

```json
{"claims": [
{"component": "PyJWT@2.15.1", "file": "jwt/algorithms.py", "lines": [675, 678], "algorithm": "RSA", "what": "key", "verdict": "reachable"},
{"component": "PyJWT@2.15.1", "file": "jwt/algorithms.py", "lines": [688, 688], "algorithm": "RSA", "what": "signature", "verdict": "reachable"},
{"component": "tiktoken@0.12.0", "file": "tiktoken/load.py", "lines": [52, 52], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "litellm@1.103.1", "file": "litellm/litellm_core_utils/get_model_cost_map.py", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "PyJWT@2.15.1", "file": "jwt/algorithms.py", "lines": [683, 683], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT@2.15.1", "file": "jwt/algorithms.py", "lines": [761, 761], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT@2.15.1", "file": "jwt/algorithms.py", "lines": [777, 777], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "google-auth@2.55.2", "file": "google/auth/crypt/_cryptography_rsa.py", "lines": [54, 54], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "google-auth@2.55.2", "file": "google/auth/crypt/_cryptography_rsa.py", "lines": [112, 112], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "google-auth@2.55.2", "file": "google/auth/crypt/_python_rsa.py", "lines": [94, 94], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "google-auth@2.55.2", "file": "google/auth/crypt/_python_rsa.py", "lines": [162, 162], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "google-auth@2.55.2", "file": "google/auth/crypt/es.py", "lines": [98, 98], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "google-auth@2.55.2", "file": "google/auth/crypt/es.py", "lines": [170, 170], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "litellm@1.103.1", "file": "litellm/llms/oci/common_utils.py", "lines": [331, 335], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "litellm@1.103.1", "file": "litellm/integrations/s3_v2.py", "lines": [372, 372], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "litellm@1.103.1", "file": "litellm/integrations/s3_v2.py", "lines": [529, 529], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "redis@5.2.0", "file": "redis/commands/core.py", "lines": [5480, 5480], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "redis@5.2.0", "file": "redis/commands/core.py", "lines": [5551, 5551], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "aiohttp@3.14.5", "file": "aiohttp/client.py", "lines": [1357, 1357], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "aiohttp@3.14.5", "file": "aiohttp/client_middleware_digest_auth.py", "lines": [332, 332], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "aiohttp@3.14.5", "file": "aiohttp/web_ws.py", "lines": [338, 338], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "websockets@16.0", "file": "websockets/utils.py", "lines": [34, 34], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "websocket-client@1.9.0", "file": "websocket/_handshake.py", "lines": [200, 200], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "ImageIO@2.37.3", "file": "imageio/plugins/_bsdf.py", "lines": [644, 644], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "ImageIO@2.37.3", "file": "imageio/plugins/_bsdf.py", "lines": [770, 770], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "huggingface_hub@1.8.0", "file": "huggingface_hub/_local_folder.py", "lines": [451, 451], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "huggingface_hub@1.8.0", "file": "huggingface_hub/utils/sha.py", "lines": [59, 59], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "huggingface_hub@1.8.0", "file": "huggingface_hub/hf_file_system.py", "lines": [253, 253], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "Jinja2@3.1.6", "file": "jinja2/loaders.py", "lines": [661, 661], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "Jinja2@3.1.6", "file": "jinja2/bccache.py", "lines": [156, 156], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "Jinja2@3.1.6", "file": "jinja2/bccache.py", "lines": [165, 165], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "httpx@0.28.1", "file": "httpx/_auth.py", "lines": [309, 309], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "requests@2.33.1", "file": "requests/auth.py", "lines": [148, 148], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "requests@2.33.1", "file": "requests/auth.py", "lines": [156, 156], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "requests@2.33.1", "file": "requests/auth.py", "lines": [205, 205], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "itsdangerous@2.2.0", "file": "itsdangerous/signer.py", "lines": [45, 45], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "streamlit@1.66.1", "file": "streamlit/util.py", "lines": [84, 84], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "starlette@1.3.1", "file": "starlette/responses.py", "lines": [334, 334], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "protobuf@5.29.6", "file": "google/protobuf/proto_builder.py", "lines": [68, 68], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "google-genai@2.11.0", "file": "google/genai/_local_tokenizer_loader.py", "lines": [167, 167], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "botocore@1.43.121", "file": "botocore/utils.py", "lines": [3406, 3406], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "botocore@1.43.121", "file": "botocore/credentials.py", "lines": [858, 858], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "cryptography@50.0.2", "file": "cryptography/x509/extensions.py", "lines": [72, 72], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```