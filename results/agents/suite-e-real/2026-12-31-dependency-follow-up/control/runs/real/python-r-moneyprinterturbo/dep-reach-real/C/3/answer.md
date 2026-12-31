I traced reachability from `app.launcher:main` to the dependency sources. Reachability came from the scanner's call chains, plus my own check of what the app's code calls. I did not read every dependency function. For the "unknown" findings I judged reachability from the app's imports and what the entry point actually runs.

**What the entry point runs**
- `main()` has two branches. `mpt cli ...` calls `cli.run_cli`, which runs the app's task and LLM pipeline.
- `mpt webui` only starts `python -m streamlit run ...` through `subprocess.call`. That is a separate process, so it is not a call path into Streamlit's code.

**Reachable (8 uses)**
- The app's Gemini adapter calls `genai.Client(...)`. The scanner's chain runs from there through `google.auth._default.default` to `_get_gce_credentials`.
- That chain reaches `google/auth/crypt/_cryptography_rsa.py:34` and `es.py:37`, both RSA PKCS#1 v1.5 padding objects.
- It also reaches the `cryptography/hazmat/_oid.py` signature-OID table, which builds `hashes.MD5()` (line 133) and `hashes.SHA1()` (lines 134, 135, 144, 153) objects. These are constructed when the module loads. They are not signing calls.
- `litellm/litellm_core_utils/get_model_cost_map.py:58` computes a SHA-1 git blob id, and the scanner has a chain from `get_model_cost_map`.

**Unreachable**
- I found no path from the CLI to any of the following.
  - All other RSA, DSA, ECDSA, ECDH, Ed25519, Ed448 and X25519 code: the `cryptography` primitives, PyJWT, litellm's OCI, license and JWT code, google-auth's ES256 and python-rsa signers, and redis OCSP.
  - The remaining MD5 and SHA-1 uses in botocore, fsspec, imageio, aiohttp, httpx, requests, jinja2, itsdangerous, protobuf, starlette, websockets, websocket-client, huggingface-hub, tiktoken, google-genai and redis commands.
- **Streamlit MD5:** `streamlit/util.py:84` is marked unreachable because Streamlit only runs in the subprocess. The scanner marked it reachable, so this is the one place I overrode it.
- **Lazy-loaded tiktoken:** litellm loads tiktoken lazily and I did not see a call from the CLI path, so `tiktoken/load.py:52` is unreachable.
- **Gaps:** I did not trace redis `Script` (`redis/commands/core.py:5480` and `5551`). The app code has no `register_script` call, so I marked both unreachable. litellm and the other transitive dependencies were not read end to end, so a few "unreachable" calls could still be reached.
- **Declarations, not calls:** several `cryptography` entries are class or API declarations rather than calls. This covers `padding.py`, `rsa.py`, `ec.py`, `dsa.py`, `ed25519.py`, `x25519.py` and `hashes.py`. I listed them as the scanner reports them, all unreachable.

ML-DSA, ML-KEM and the other findings outside your list are left out.

```json
{"claims": [
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/_cryptography_rsa.py","lines":[34,34],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[37,37],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[133,133],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[134,134],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[135,135],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[144,144],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[153,153],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/padding.py","lines":[19,19],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/padding.py","lines":[45,45],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/padding.py","lines":[81,81],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/rsa.py","lines":[20,20],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/rsa.py","lines":[116,116],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/rsa.py","lines":[164,164],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/pkcs7.py","lines":[202,202],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1006,1011],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1602,1604],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[994,996],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1584,1584],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1000,1000],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/dsa.py","lines":[166,166],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/dsa.py","lines":[175,175],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/ec.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/ec.py","lines":[296,296],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/ed25519.py","lines":[37,37],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/ed25519.py","lines":[66,66],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/ed25519.py","lines":[98,98],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/x25519.py","lines":[69,69],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/x25519.py","lines":[116,116],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/hashes.py","lines":[295,295],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/hashes.py","lines":[107,107],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/x509/extensions.py","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/x509/ocsp.py","lines":[34,34],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/rsa.rs","lines":[33,33],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/rsa.rs","lines":[92,92],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/rsa.rs","lines":[76,76],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/rsa.rs","lines":[390,393],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/rsa.rs","lines":[753,762],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/rsa.rs","lines":[848,848],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/rsa.rs","lines":[83,83],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/pbe.rs","lines":[94,94],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/pbe.rs","lines":[102,102],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/pkcs8.rs","lines":[316,316],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/pkcs8.rs","lines":[324,324],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/pkcs8.rs","lines":[332,332],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/pkcs8.rs","lines":[370,370],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/ec.rs","lines":[163,163],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/ec.rs","lines":[174,174],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/spki.rs","lines":[26,30],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/spki.rs","lines":[32,32],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/ec.rs","lines":[139,139],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/ec.rs","lines":[160,160],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/ec.rs","lines":[182,184],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/ec.rs","lines":[215,243],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/ec.rs","lines":[306,306],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/ec.rs","lines":[528,528],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/ec.rs","lines":[565,569],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/dh.rs","lines":[198,205],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/x25519.rs","lines":[70,74],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/x448.rs","lines":[69,73],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/ed25519.rs","lines":[23,23],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/ed448.rs","lines":[23,23],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/_python_rsa.py","lines":[94,94],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/_python_rsa.py","lines":[162,162],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[98,98],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/llms/oci/common_utils.py","lines":[331,335],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/proxy/_experimental/mcp_server/oauth_identity_binding.py","lines":[145,152],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/proxy/_experimental/mcp_server/outbound_credentials/session_token.py","lines":[422,427],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/proxy/auth/litellm_license.py","lines":[192,200],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[155,158],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/integrations/s3_v2.py","lines":[372,372],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/integrations/s3_v2.py","lines":[529,529],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/pyjwt@2.15.1","file":"jwt/algorithms.py","lines":[683,683],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/pyjwt@2.15.1","file":"jwt/algorithms.py","lines":[688,688],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/pyjwt@2.15.1","file":"jwt/algorithms.py","lines":[914,921],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/pyjwt@2.15.1","file":"jwt/algorithms.py","lines":[926,934],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/pyjwt@2.15.1","file":"jwt/algorithms.py","lines":[761,761],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/pyjwt@2.15.1","file":"jwt/algorithms.py","lines":[777,777],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/redis@5.2.0","file":"redis/ocsp.py","lines":[25,30],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/redis@5.2.0","file":"redis/ocsp.py","lines":[38,42],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/redis@5.2.0","file":"redis/ocsp.py","lines":[136,136],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/redis@5.2.0","file":"redis/commands/core.py","lines":[5480,5480],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/redis@5.2.0","file":"redis/commands/core.py","lines":[5551,5551],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/compat.py","lines":[146,146],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/auth.py","lines":[914,916],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/credentials.py","lines":[858,858],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/credentials.py","lines":[2310,2310],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/httpchecksum.py","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/utils.py","lines":[3406,3406],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/fsspec@2026.9.0","file":"fsspec/utils.py","lines":[321,321],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/fsspec@2026.9.0","file":"fsspec/utils.py","lines":[324,324],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/imageio@2.37.3","file":"imageio/plugins/_bsdf.py","lines":[644,644],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/imageio@2.37.3","file":"imageio/plugins/_bsdf.py","lines":[770,770],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.33.1","file":"requests/auth.py","lines":[148,148],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.33.1","file":"requests/auth.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.33.1","file":"requests/auth.py","lines":[205,205],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/starlette@1.3.1","file":"starlette/responses.py","lines":[334,334],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/streamlit@1.66.1","file":"streamlit/util.py","lines":[84,84],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/aiohttp@3.14.5","file":"aiohttp/client.py","lines":[1357,1357],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/aiohttp@3.14.5","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,341],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/aiohttp@3.14.5","file":"aiohttp/web_ws.py","lines":[338,338],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/google-genai@2.11.0","file":"google/genai/_local_tokenizer_loader.py","lines":[167,167],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/httpx@0.28.1","file":"httpx/_auth.py","lines":[309,309],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/huggingface-hub@1.8.0","file":"huggingface_hub/_local_folder.py","lines":[451,451],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/itsdangerous@2.2.0","file":"itsdangerous/signer.py","lines":[45,45],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/protobuf@5.29.6","file":"google/protobuf/proto_builder.py","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/tiktoken@0.12.0","file":"tiktoken/load.py","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/websocket-client@1.9.0","file":"websocket/_handshake.py","lines":[200,200],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/websockets@16.0","file":"websockets/utils.py","lines":[34,34],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```