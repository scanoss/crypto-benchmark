I found 3 reachable uses and 47 unreachable ones, all in dependencies. I traced reachability by reading call paths in the source, not with a call-graph tool, so the unreachable list is a judgement.

**Reachable**
- **pypdf `_writer.py:144` (MD5):** this computes the document ID. `strix/interface/viewer/report_pdf.py` calls `PdfWriter.write`, and that call can be reached from the `strix view` viewer server (`main` → `run_view` → `serve` → report handler).
- **reportlab `pdfdoc.py:137` (MD5):** this seeds the PDF ID. It runs whenever `SimpleDocTemplate` builds a document in `report_pdf.py`.
- **tiktoken `load.py:51` (SHA-1):** this builds the cache key. `main` starts `start_import_warmup`, which imports `litellm`. At import, litellm's `default_encoding.py` calls `tiktoken.get_encoding("cl100k_base")`, which reaches this line.

**Unreachable**
- **Digest-auth code in aiohttp, requests and httpx.** The app never uses `HTTPDigestAuth` or `DigestAuth`. I list only the SHA-1/MD5 call sites in aiohttp's digest middleware (line 332) and requests (lines 179, 187, 237). I left out the hash-lookup tables in the aiohttp middleware (lines 38–41) and httpx (lines 177–180). httpx's `_auth.py` has only the SHA-1 call at line 309 in my list.
- **WebSocket handshake SHA-1.** This is in aiohttp (client and server) and websockets, and nothing in the app opens a WebSocket.
- **Jinja2 SHA-1.** The app uses `FileSystemLoader` with no bytecode cache or `ModuleLoader`.
- **pypdf encryption MD5.** The app encrypts with AES-256 (`algorithm="AES-256"`, V5), and that path uses SHA-2 only. pypdf's `hash_value` SHA-1 is only reached through `compress_identical_objects`, which the app doesn't call.
- **reportlab MD5 helpers.** These are for PostScript, images, CID fonts, font finding, PDF encryption and soft masks. The app uses none of them.
- **Proxy, provider and optional modules.**
  - litellm: the proxy code, the OCI provider, and `git_blob_id` (no callers).
  - botocore, google-auth, PyJWT and cryptography (nothing in the app's import chain loads them).
  - fsspec, huggingface_hub and starlette.
  - openai-agents `mcp/util.py`. Its tool-name SHA-1 is only reached through `MCPUtil.get_all_function_tools`, and the app builds its own MCP tools instead.

I left out bare `load_pem_*` key loads, because the call doesn't fix an algorithm.

```json
{"claims": [
{"component": "pypdf@6.14.2", "file": "pypdf/_writer.py", "lines": [144, 144], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "reportlab@5.0.0", "file": "reportlab/pdfbase/pdfdoc.py", "lines": [137, 137], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "tiktoken@0.13.0", "file": "tiktoken/load.py", "lines": [51, 51], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "aiohttp@3.14.5", "file": "aiohttp/client.py", "lines": [1357, 1357], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "aiohttp@3.14.5", "file": "aiohttp/web_ws.py", "lines": [338, 338], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "aiohttp@3.14.5", "file": "aiohttp/client_middleware_digest_auth.py", "lines": [332, 332], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "requests@2.34.2", "file": "requests/auth.py", "lines": [179, 179], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "requests@2.34.2", "file": "requests/auth.py", "lines": [187, 187], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "requests@2.34.2", "file": "requests/auth.py", "lines": [237, 237], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "httpx@0.28.1", "file": "httpx/_auth.py", "lines": [309, 309], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "Jinja2@3.1.6", "file": "jinja2/loaders.py", "lines": [661, 661], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "Jinja2@3.1.6", "file": "jinja2/bccache.py", "lines": [156, 156], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "Jinja2@3.1.6", "file": "jinja2/bccache.py", "lines": [165, 165], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "websockets@15.0.1", "file": "websockets/utils.py", "lines": [32, 32], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pypdf@6.14.2", "file": "pypdf/_encryption.py", "lines": [211, 211], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pypdf@6.14.2", "file": "pypdf/_encryption.py", "lines": [221, 221], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pypdf@6.14.2", "file": "pypdf/_encryption.py", "lines": [267, 267], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pypdf@6.14.2", "file": "pypdf/_encryption.py", "lines": [271, 271], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pypdf@6.14.2", "file": "pypdf/_encryption.py", "lines": [349, 349], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pypdf@6.14.2", "file": "pypdf/_encryption.py", "lines": [1013, 1013], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pypdf@6.14.2", "file": "pypdf/generic/_base.py", "lines": [87, 87], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "reportlab@5.0.0", "file": "reportlab/pdfgen/canvas.py", "lines": [992, 992], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "reportlab@5.0.0", "file": "reportlab/pdfgen/canvas.py", "lines": [998, 998], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "reportlab@5.0.0", "file": "reportlab/pdfgen/canvas.py", "lines": [1135, 1137], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "reportlab@5.0.0", "file": "reportlab/pdfbase/pdfdoc.py", "lines": [2179, 2179], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "reportlab@5.0.0", "file": "reportlab/pdfbase/cidfonts.py", "lines": [88, 88], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "reportlab@5.0.0", "file": "reportlab/lib/fontfinder.py", "lines": [219, 219], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "reportlab@5.0.0", "file": "reportlab/lib/pdfencrypt.py", "lines": [344, 344], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "reportlab@5.0.0", "file": "reportlab/lib/pdfencrypt.py", "lines": [373, 373], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "reportlab@5.0.0", "file": "reportlab/lib/pdfencrypt.py", "lines": [395, 395], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "reportlab@5.0.0", "file": "reportlab/lib/pdfencrypt.py", "lines": [432, 432], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "litellm@1.112.2", "file": "litellm/litellm_core_utils/get_model_cost_map.py", "lines": [509, 509], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "litellm@1.112.2", "file": "litellm/proxy/control_plane/audit/s3.py", "lines": [158, 158], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "litellm@1.112.2", "file": "litellm/proxy/auth/password_policy.py", "lines": [128, 128], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "litellm@1.112.2", "file": "litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py", "lines": [163, 166], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "litellm@1.112.2", "file": "litellm/llms/oci/common_utils.py", "lines": [463, 467], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "openai-agents@0.19.0", "file": "agents/mcp/util.py", "lines": [427, 427], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "PyJWT@2.13.0", "file": "jwt/algorithms.py", "lines": [597, 597], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT@2.13.0", "file": "jwt/algorithms.py", "lines": [602, 602], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT@2.13.0", "file": "jwt/algorithms.py", "lines": [675, 675], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT@2.13.0", "file": "jwt/algorithms.py", "lines": [691, 691], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT@2.13.0", "file": "jwt/algorithms.py", "lines": [908, 908], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT@2.13.0", "file": "jwt/algorithms.py", "lines": [932, 932], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "google-auth@2.55.1", "file": "google/auth/crypt/es.py", "lines": [98, 98], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "google-auth@2.55.1", "file": "google/auth/crypt/es.py", "lines": [170, 170], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "google-auth@2.55.1", "file": "google/auth/crypt/_cryptography_rsa.py", "lines": [54, 54], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "google-auth@2.55.1", "file": "google/auth/crypt/_cryptography_rsa.py", "lines": [112, 112], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "cryptography@48.0.1", "file": "cryptography/x509/extensions.py", "lines": [72, 72], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "botocore@1.44.19", "file": "botocore/signers.py", "lines": [377, 377], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "botocore@1.44.19", "file": "botocore/utils.py", "lines": [3420, 3420], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "huggingface_hub@1.21.0", "file": "huggingface_hub/_local_folder.py", "lines": [473, 473], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "fsspec@2026.6.0", "file": "fsspec/utils.py", "lines": [313, 316], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "starlette@1.3.1", "file": "starlette/responses.py", "lines": [334, 334], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"}
]}
```