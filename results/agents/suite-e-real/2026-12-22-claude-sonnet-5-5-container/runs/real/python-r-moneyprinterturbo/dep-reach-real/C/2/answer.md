I traced the entry point only partly, so treat the "reachable" list as the safer half of this answer. Starting from `app.launcher:main`, the `cli` branch calls `run_cli` and then `tm.start`. The `webui` branch only starts a `streamlit` subprocess, so I didn't follow it as a call path.

I did not read the call chains in `app/` and in each dependency beyond a few spot checks. Most verdicts come from the scanner's reachability field, which I adjusted in a few places. Every "unknown" scanner verdict is my own call. I read the app's imports to make it, but I did not trace each one.

- **Reachable.**
  - **JWT/RSA (pyjwt).** The app's `chatgpt_auth.py` calls `jwt.decode` with RS256, which reaches RSA PKCS#1 v1.5 verification in `jwt/algorithms.py` (line 688). The key is built from a JWK at lines 675-678. The scanner labelled these "unknown". I upgraded them because the app calls `jwt.decode` directly.
  - **Google auth RSA padding.** `google.genai` calls `load_auth`, then `google.auth._default.default`, which loads `google/auth/crypt/_cryptography_rsa.py` and `es.py`. Both create `PKCS1v15()` objects at module level (RSA).
  - **Hash constants and cryptography.** The same path reaches `cryptography/hazmat/_oid.py`, which builds MD5 and SHA-1 hash objects.
  - **litellm.** `litellm` computes a SHA-1 in `get_model_cost_map.py`, which the scanner marks reachable.
  - **streamlit.** `streamlit` computes an MD5 in `util.py`, which the scanner marks reachable. That is odd for a CLI entry point, and I didn't check it.
  - **tiktoken SHA-1.** The `tiktoken` cache-key SHA-1 is reachable if `litellm` is imported. I inferred this from the `litellm` import and did not read the call path.
- **Unreachable.** These are the scanner's "unreachable" findings, plus the "unknown" ones where I found no call from the app. The latter are OCSP in `redis`, JWT ES-family and PS-family paths that the app doesn't use, google-auth ES/python-rsa signing, litellm OCI and license code, and the `aiohttp`, `botocore`, `httpx` and `websockets` hashes.
- **Left out.** I did not list the Rust sources inside `cryptography`, or the `padding.py` constants, because I couldn't tie them to a Python call.
- **Not covered.** I did not check ECDSA, ECDH, Ed25519 or X25519 for reachability beyond the scanner's output.

```json
{"claims": [
{"component":"cryptography","file":"cryptography/hazmat/_oid.py","lines":[133,133],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"cryptography","file":"cryptography/hazmat/_oid.py","lines":[134,134],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"cryptography","file":"cryptography/hazmat/_oid.py","lines":[135,135],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"cryptography","file":"cryptography/hazmat/_oid.py","lines":[144,144],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"cryptography","file":"cryptography/hazmat/_oid.py","lines":[153,153],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"google-auth","file":"google/auth/crypt/_cryptography_rsa.py","lines":[34,34],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"google-auth","file":"google/auth/crypt/es.py","lines":[37,37],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"litellm","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"streamlit","file":"streamlit/util.py","lines":[84,84],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pyjwt","file":"jwt/algorithms.py","lines":[688,688],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"pyjwt","file":"jwt/algorithms.py","lines":[675,678],"algorithm":"RSA","what":"key","verdict":"reachable"},
{"component":"tiktoken","file":"tiktoken/load.py","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/asymmetric/dsa.py","lines":[166,166],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/asymmetric/dsa.py","lines":[175,175],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/asymmetric/rsa.py","lines":[164,164],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/asymmetric/rsa.py","lines":[116,116],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/asymmetric/ec.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/asymmetric/ec.py","lines":[296,296],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/asymmetric/ed25519.py","lines":[37,37],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/asymmetric/ed25519.py","lines":[66,66],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/asymmetric/ed25519.py","lines":[98,98],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/asymmetric/x25519.py","lines":[69,69],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/asymmetric/x25519.py","lines":[116,116],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/hashes.py","lines":[107,107],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/hashes.py","lines":[295,295],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/serialization/pkcs7.py","lines":[202,202],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[994,996],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1000,1000],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"cryptography","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1006,1011],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/es.py","lines":[98,98],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/es.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/_python_rsa.py","lines":[94,94],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"google-auth","file":"google/auth/crypt/_python_rsa.py","lines":[162,162],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pyjwt","file":"jwt/algorithms.py","lines":[683,683],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pyjwt","file":"jwt/algorithms.py","lines":[914,921],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pyjwt","file":"jwt/algorithms.py","lines":[926,934],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pyjwt","file":"jwt/algorithms.py","lines":[761,761],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pyjwt","file":"jwt/algorithms.py","lines":[777,777],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/llms/oci/common_utils.py","lines":[331,335],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/auth/litellm_license.py","lines":[192,200],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[155,158],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/_experimental/mcp_server/outbound_credentials/session_token.py","lines":[422,427],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/proxy/_experimental/mcp_server/oauth_identity_binding.py","lines":[145,152],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"litellm","file":"litellm/integrations/s3_v2.py","lines":[372,372],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"litellm","file":"litellm/integrations/s3_v2.py","lines":[529,529],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"redis","file":"redis/ocsp.py","lines":[25,30],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"redis","file":"redis/ocsp.py","lines":[38,42],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"redis","file":"redis/ocsp.py","lines":[136,136],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"redis","file":"redis/commands/core.py","lines":[5480,5480],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"redis","file":"redis/commands/core.py","lines":[5551,5551],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/client.py","lines":[1357,1357],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,341],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"aiohttp","file":"aiohttp/web_ws.py","lines":[338,338],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/auth.py","lines":[914,916],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"botocore","file":"botocore/compat.py","lines":[146,146],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/credentials.py","lines":[858,858],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/credentials.py","lines":[2310,2310],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/httpchecksum.py","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"botocore","file":"botocore/utils.py","lines":[3406,3406],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"fsspec","file":"fsspec/utils.py","lines":[321,321],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"fsspec","file":"fsspec/utils.py","lines":[324,324],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"imageio","file":"imageio/plugins/_bsdf.py","lines":[644,644],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"imageio","file":"imageio/plugins/_bsdf.py","lines":[770,770],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[148,148],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"requests","file":"requests/auth.py","lines":[205,205],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"starlette","file":"starlette/responses.py","lines":[334,334],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"google-genai","file":"google/genai/_local_tokenizer_loader.py","lines":[167,167],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"httpx","file":"httpx/_auth.py","lines":[309,309],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"huggingface-hub","file":"huggingface_hub/_local_folder.py","lines":[451,451],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"itsdangerous","file":"itsdangerous/signer.py","lines":[45,45],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"jinja2","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"jinja2","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"jinja2","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"protobuf","file":"google/protobuf/proto_builder.py","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websocket-client","file":"websocket/_handshake.py","lines":[200,200],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"websockets","file":"websockets/utils.py","lines":[34,34],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```