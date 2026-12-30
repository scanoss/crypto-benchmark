Four uses in the dependencies are reachable from `strix.interface.main:main`. The other ten I listed are not. This is a static review done by reading the code and tracing imports and call sites by hand. I did not build a full call graph.

**Reachable**
- **reportlab `pdfdoc.py:137`**: MD5 over the PDF document ID. `main` dispatches `strix view`, which leads to the viewer server and then `report_pdf.build_encrypted_report`. That builds a reportlab document.
- **websockets `utils.py:32`**: SHA-1 for the WebSocket accept key. The Caido SDK opens a gql `WebsocketsTransport`, and the websockets client handshake calls `accept_key`.
- **tiktoken `load.py:51`**: SHA-1 for the cache-file name. The app calls `litellm.token_counter`, which uses tiktoken.
- **openai-agents `mcp/util.py:427`**: SHA-1 to shorten long MCP tool names. The app connects MCP servers through `agents`. The hash runs only when a tool name is too long, but the call is on a path from the app.

**Unreachable**
- **requests `auth.py`**: the digest-auth MD5 and SHA-1 calls. The app does not use `HTTPDigestAuth`.
- **httpx `_auth.py:309`**: SHA-1 in `DigestAuth`, which the app does not use.
- **aiohttp**: the WebSocket-client SHA-1 (`client.py`), the WebSocket-server SHA-1 (`web_ws.py`) and the digest-auth SHA-1 (`client_middleware_digest_auth.py`). gql's websockets transport is used instead, not aiohttp's WebSocket client.
- **Jinja2**: SHA-1 in `ModuleLoader` and in the bytecode cache. The app uses only `FileSystemLoader`, with no bytecode cache.
- **pypdf `_encryption.py`**: MD5 in the RC4 and AES-128 paths. The app encrypts with AES-256 (V5), which does not use MD5. pypdf's `_rolling_checksum` MD5 has no caller.
- **reportlab `canvas.py` and `cidfonts.py`**: image-name MD5, PostScript-name MD5, and the font-map hash. The report code draws no images and uses no CID fonts.
- **reportlab `pdfencrypt.py`**: the MD5 calls in PDF encryption. reportlab is never asked to encrypt; pypdf does that.
- **litellm**: SHA-1 and MD5 in `get_model_cost_map.py` (`git_blob_id` has no caller), the password policy and the S3 audit log. The RSA key generation in the MCP JWT signer guardrail and the PEM key loads (Copilot, OCI, JWT signing, session token, license) are also unreachable. They sit in the proxy server or in provider-specific code the app does not use.
- **PyJWT**: the RSA, RSA-PSS, ECDSA and Ed25519 sign and verify calls. Nothing the app uses imports PyJWT.
- **google-auth `crypt/es.py`**: ECDSA sign, verify and PEM key loads. The app does not use google-auth.

I did not enumerate the Python wrappers inside the `cryptography` package. I also left out botocore, huggingface_hub, fsspec, starlette and the google-auth RSA signer: botocore's MD5 and SHA-1 calls and the huggingface_hub, fsspec and starlette hash calls, which sit in code the app does not appear to call, and the google-auth `crypt/_cryptography_rsa.py` PEM key loads. I did not confirm that those are unreachable.

```json
{"claims": [
{"component": "reportlab@5.0.0", "file": "reportlab/pdfbase/pdfdoc.py", "lines": [137, 137], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "websockets@15.0.1", "file": "websockets/utils.py", "lines": [32, 32], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "tiktoken@0.13.0", "file": "tiktoken/load.py", "lines": [51, 51], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "openai-agents@0.19.0", "file": "agents/mcp/util.py", "lines": [427, 429], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "requests@2.34.2", "file": "requests/auth.py", "lines": [179, 179], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "requests@2.34.2", "file": "requests/auth.py", "lines": [187, 187], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "requests@2.34.2", "file": "requests/auth.py", "lines": [237, 237], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "httpx@0.28.1", "file": "httpx/_auth.py", "lines": [309, 309], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "aiohttp@3.14.5", "file": "aiohttp/client.py", "lines": [1357, 1357], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "aiohttp@3.14.5", "file": "aiohttp/web_ws.py", "lines": [338, 338], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "aiohttp@3.14.5", "file": "aiohttp/client_middleware_digest_auth.py", "lines": [332, 332], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "Jinja2@3.1.6", "file": "jinja2/loaders.py", "lines": [661, 661], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "Jinja2@3.1.6", "file": "jinja2/bccache.py", "lines": [156, 156], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "Jinja2@3.1.6", "file": "jinja2/bccache.py", "lines": [165, 165], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pypdf@6.14.2", "file": "pypdf/_encryption.py", "lines": [211, 211], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pypdf@6.14.2", "file": "pypdf/_encryption.py", "lines": [221, 221], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pypdf@6.14.2", "file": "pypdf/_encryption.py", "lines": [267, 267], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pypdf@6.14.2", "file": "pypdf/_encryption.py", "lines": [271, 271], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pypdf@6.14.2", "file": "pypdf/_encryption.py", "lines": [349, 349], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pypdf@6.14.2", "file": "pypdf/_encryption.py", "lines": [1013, 1013], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pypdf@6.14.2", "file": "pypdf/_writer.py", "lines": [144, 144], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "reportlab@5.0.0", "file": "reportlab/lib/utils.py", "lines": [58, 58], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "reportlab@5.0.0", "file": "reportlab/pdfgen/canvas.py", "lines": [1135, 1135], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "reportlab@5.0.0", "file": "reportlab/pdfbase/cidfonts.py", "lines": [88, 88], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "reportlab@5.0.0", "file": "reportlab/lib/pdfencrypt.py", "lines": [344, 344], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "litellm@1.112.2", "file": "litellm/litellm_core_utils/get_model_cost_map.py", "lines": [509, 509], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "litellm@1.112.2", "file": "litellm/proxy/auth/password_policy.py", "lines": [128, 128], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "litellm@1.112.2", "file": "litellm/proxy/control_plane/audit/s3.py", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "litellm@1.112.2", "file": "litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py", "lines": [163, 163], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "PyJWT@2.13.0", "file": "jwt/algorithms.py", "lines": [597, 597], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT@2.13.0", "file": "jwt/algorithms.py", "lines": [602, 602], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT@2.13.0", "file": "jwt/algorithms.py", "lines": [675, 675], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT@2.13.0", "file": "jwt/algorithms.py", "lines": [691, 691], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT@2.13.0", "file": "jwt/algorithms.py", "lines": [908, 908], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT@2.13.0", "file": "jwt/algorithms.py", "lines": [932, 932], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "google-auth@2.55.1", "file": "google/auth/crypt/es.py", "lines": [98, 98], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "google-auth@2.55.1", "file": "google/auth/crypt/es.py", "lines": [170, 170], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"}
]}
```