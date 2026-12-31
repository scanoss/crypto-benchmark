This is a best-effort list, not an exhaustive one. I traced reachability by hand from `strix.interface.main:main`, using targeted greps and the scanner inventory as a second pass.

**Limits**
- I skipped `cryptography`'s own internals (key classes, OID constants, Rust backend). Those are implementation, not application-driven calls.
- I did not read every call chain to the end. Provider-specific `litellm` code counts as reachable when `litellm.acompletion` dispatches to it, and `botocore` is a judgment call (see below).
- The app has no direct DSA or X25519 call sites in the dependencies I checked.

**Reachable**
- **PDF report.** `strix/interface/viewer/server.py` calls `report_pdf.build_encrypted_report`, which uses reportlab and then pypdf's `PdfWriter.encrypt(..., algorithm="AES-256")`.
  - reportlab `pdfbase/pdfdoc.py:137` computes an MD5 document signature on every document.
  - pypdf `_writer.py:144` computes an MD5 file identifier.
  - The MD5 key-derivation paths in pypdf `_encryption.py` are unreachable, because AES-256 uses the V5 algorithm (SHA-256 based) and not the MD5 one.
  - reportlab's own PDF encryption (`pdfencrypt.py`) is unreachable, because the app encrypts through pypdf.
- **`tiktoken/load.py:51` (SHA-1).** `litellm`'s `default_encoding` calls `tiktoken.get_encoding` when it is imported, and the cache lookup hashes the blob path with SHA-1.
- **`openai-agents` `agents/mcp/util.py:427` (SHA-1).** `Runner.run_streamed` reaches the MCP tool-name shortening code.
- **`litellm` provider branches** that `acompletion` dispatches to (RSA):
  - OCI: `llms/oci/common_utils.py` loads an RSA key at 121-124 and signs with PKCS#1 v1.5 at 463-467.
  - GitHub Copilot: `llms/github_copilot/app_auth.py:336-340` signs an RS256 JWT through PyJWT.
- **PyJWT RSA path** (reached through the Copilot code): `jwt/algorithms.py:462-464` loads the key, and `:597` signs.
- **`google-auth` RSA signer** (reached through `litellm`'s Vertex service-account credentials): `google/auth/crypt/_cryptography_rsa.py:133-135` loads the key, and `:112` signs.
- **`aiohttp`, `websockets`, `botocore`, `fsspec`, `huggingface_hub` hashes.** I marked these unreachable. I saw no call path from the app to their SHA-1 or MD5 sites. The weakest case is `botocore`: `litellm`'s Bedrock route could reach its credential-cache SHA-1, but only when the credential configuration triggers it.

**Unreachable**
- **HTTP auth and checksum code.** I saw no path from the app to any of these.
  - `requests` digest auth (`auth.py:179`, `187`, `237`).
  - `httpx` `DigestAuth` (`_auth.py:309`).
  - `aiohttp` digest auth and WebSocket accept (`client_middleware_digest_auth.py:332-341`, `client.py:1357`, `web_ws.py:338`).
  - `websockets/utils.py:32`.
  - `starlette/responses.py:334`.
  - `botocore` SHA-1 and MD5 sites (`credentials.py:858`, `credentials.py:2310`, `utils.py:3420`, `httpchecksum.py:169`, `compat.py:146`, `compat.py:162`).
  - `fsspec/utils.py:313` and `316`.
  - `huggingface_hub/_local_folder.py:473`.
- **`jinja2` SHA-1** (`bccache.py:156`, `165`; `loaders.py:661`). The app uses `FileSystemLoader` with no bytecode cache.
- **reportlab MD5 sites.** `canvas.py:1135` and `1137` (PostScript), `lib/utils.py:58` (only used when images are drawn), and `fontfinder.py:219` (font finder). I found no call from the report code to any of them.
- **`litellm` proxy and control-plane code.** The app never starts the proxy.
  - `proxy/control_plane/audit/s3.py:158` (MD5) and `proxy/auth/password_policy.py:128` (SHA-1).
  - `proxy/auth/litellm_license.py` (RSA-PSS verify), `proxy/mcp_server/oauth_identity_binding.py` (verify), `proxy/mcp_server/outbound_credentials/session_token.py` (RSA sign and key loading), and `mcp_jwt_signer.py:163` (RSA key generation).
  - `llms/base_llm/auth/jwt_signing.py` (ES256 key load and sign).
  - `get_model_cost_map.py:509` (`git_blob_id`, which I found no caller for).
- **`google-auth` ECDSA code** (`crypt/es.py`) and RSA verify (`_cryptography_rsa.py:54`).
- **PyJWT** ECDSA, PSS and EdDSA code paths. The algorithm is chosen at runtime, and the only app-reachable caller I found uses RS256.

```json
{"claims": [
{"component":"reportlab","file":"reportlab/pdfbase/pdfdoc.py","lines":[137,137],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pypdf","file":"pypdf/_writer.py","lines":[144,144],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"tiktoken","file":"tiktoken/load.py","lines":[51,51],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"openai-agents","file":"agents/mcp/util.py","lines":[427,427],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"litellm","file":"litellm/llms/oci/common_utils.py","lines":[121,124],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"litellm","file":"litellm/llms/oci/common_utils.py","lines":[463,467],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"litellm","file":"litellm/llms/github_copilot/app_auth.py","lines":[336,340],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"pyjwt","file":"jwt/algorithms.py","lines":[462,464],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"pyjwt","file":"jwt/algorithms.py","lines":[597,597],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"google-auth","file":"google/auth/crypt/_cryptography_rsa.py","lines":[133,135],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"google-auth","file":"google/auth/crypt/_cryptography_rsa.py","lines":[112,112],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"pypdf","file":"pypdf/_encryption.py","lines":[211,211],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf","file":"pypdf/_encryption.py","lines":[267,267],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf","file":"pypdf/_encryption.py","lines":[349,349],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pypdf","file":"pypdf/_encryption.py","lines":[1013,1013],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/lib/pdfencrypt.py","lines":[344,344],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/lib/pdfencrypt.py","lines":[373,373],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/lib/pdfencrypt.py","lines":[395,395],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/lib/pdfencrypt.py","lines":[432,432],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/pdfgen/canvas.py","lines":[1135,1135],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/pdfgen/canvas.py","lines":[1137,1137],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/lib/utils.py","lines":[58,58],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/lib/fontfinder.py","lines":[219,219],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"reportlab","file":"reportlab/pdfbase/cidfonts.py","lines":[88,88],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[179,179],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[187,187],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[237,237],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"httpx","file":"httpx/_auth.py","lines":[309,309],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,341],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/client.py","lines":[1357,1357],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/web_ws.py","lines":[338,338],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websockets","file":"websockets/utils.py","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"jinja2","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"jinja2","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"jinja2","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"starlette","file":"starlette/responses.py","lines":[334,334],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/credentials.py","lines":[858,858],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/credentials.py","lines":[2310,2310],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/utils.py","lines":[3420,3420],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/httpchecksum.py","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/compat.py","lines":[146,146],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"fsspec","file":"fsspec/utils.py","lines":[313,313],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"fsspec","file":"fsspec/utils.py","lines":[316,316],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"huggingface-hub","file":"huggingface_hub/_local_folder.py","lines":[473,473],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"litellm","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[509,509],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/control_plane/audit/s3.py","lines":[158,158],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/auth/password_policy.py","lines":[128,128],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/auth/litellm_license.py","lines":[213,221],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/mcp_server/oauth_identity_binding.py","lines":[147,154],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/mcp_server/outbound_credentials/session_token.py","lines":[453,458],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[163,166],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"litellm","file":"litellm/llms/base_llm/auth/jwt_signing.py","lines":[43,43],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"litellm","file":"litellm/llms/base_llm/auth/jwt_signing.py","lines":[115,115],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pyjwt","file":"jwt/algorithms.py","lines":[675,675],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pyjwt","file":"jwt/algorithms.py","lines":[828,836],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pyjwt","file":"jwt/algorithms.py","lines":[908,908],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/es.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/es.py","lines":[98,98],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/_cryptography_rsa.py","lines":[54,54],"algorithm":"RSA","what":"signature","verdict":"unreachable"}
]}
```