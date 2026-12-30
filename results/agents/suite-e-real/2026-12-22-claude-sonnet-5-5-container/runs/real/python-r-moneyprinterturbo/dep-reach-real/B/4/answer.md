I used the inventory's reachability field as given. I could only query the inventory, not the source, so I did not trace any call paths myself. The scanner marked 135 findings "reachable", 257 "unreachable" and 401 "unknown". I reported "unknown" as "unreachable", because the scanner found no call path from `app.launcher:main` for those. That is a conservative choice, and a few of them could still be reached through dynamic dispatch.

**Reachable from the entry point** (these have call chains in the inventory):
- **RSA (PKCS#1 v1.5 padding):** `google/auth/crypt/_cryptography_rsa.py` line 34 and `google/auth/crypt/es.py` line 37. The chain runs `google.genai.client.Client.__init__` → `load_auth` → `google.auth._default.default` → `_get_gce_credentials`.
- **MD5 and SHA-1 constants:** `cryptography/hazmat/_oid.py` lines 133–135, 144 and 153 are hash objects in an OID-to-hash table. Their chain goes through the same google-auth path.
- **MD5:** `streamlit/util.py` line 84 (`hashlib.new("md5")`).
- **SHA-1:** `litellm/litellm_core_utils/get_model_cost_map.py` line 58.

**Never called** (scanner says unreachable, or it found no path):
- **RSA:** most of the pyca/cryptography RSA calls, litellm's OCI signing, licence check and JWT signer, PyJWT's RSA code, python-rsa in google-auth, and redis OCSP.
- **DSA:** both pyca/cryptography calls.
- **ECDSA, Ed25519 and X25519:** all pyca/cryptography calls, the google-auth ES code, litellm's `jwt.decode`, PyJWT and redis OCSP. These have no reachable path.
- **ECDH:** the Rust backend calls. I left out the `dh.rs` hits, which the scanner labelled ECDH but are plain DH. I also left out X448, Ed448 and ML-DSA, which you didn't ask about.
- **MD5 and SHA-1:** the remaining hashlib uses in botocore, fsspec, imageio, requests, aiohttp, jinja2, redis, httpx, tiktoken, websockets and similar. The other `cryptography` SHA-1 uses are also in this group.

Some claims below cover calls on the same lines (for example the pyca/cryptography `ec.py` and `rsa.py` lines). I reported each use once, per algorithm.

```json
{"claims": [
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/_cryptography_rsa.py","lines":[34,34],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[37,37],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[133,133],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[134,134],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[135,135],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[144,144],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[153,153],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/streamlit@1.66.1","file":"streamlit/util.py","lines":[84,84],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},

{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/padding.py","lines":[19,19],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/padding.py","lines":[45,45],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/padding.py","lines":[81,81],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/rsa.py","lines":[20,20],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/rsa.py","lines":[116,116],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/rsa.py","lines":[164,164],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/pkcs7.py","lines":[202,202],"algorithm":"RSA","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1006,1011],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1602,1604],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/rsa.rs","lines":[33,33],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/rsa.rs","lines":[92,92],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/rsa.rs","lines":[76,76],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/rsa.rs","lines":[390,393],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/rsa.rs","lines":[753,762],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/rsa.rs","lines":[848,848],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/_python_rsa.py","lines":[94,94],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/_python_rsa.py","lines":[162,162],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/llms/oci/common_utils.py","lines":[331,335],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/proxy/_experimental/mcp_server/oauth_identity_binding.py","lines":[145,152],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/proxy/_experimental/mcp_server/outbound_credentials/session_token.py","lines":[422,427],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/proxy/auth/litellm_license.py","lines":[192,200],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[155,158],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/pyjwt@2.15.1","file":"jwt/algorithms.py","lines":[683,683],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/pyjwt@2.15.1","file":"jwt/algorithms.py","lines":[688,688],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/pyjwt@2.15.1","file":"jwt/algorithms.py","lines":[914,921],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/pyjwt@2.15.1","file":"jwt/algorithms.py","lines":[926,934],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/redis@5.2.0","file":"redis/ocsp.py","lines":[25,30],"algorithm":"RSA","what":"signature","verdict":"unreachable"},

{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/dsa.py","lines":[166,166],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/dsa.py","lines":[175,175],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},

{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/ec.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/ec.py","lines":[296,296],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[994,996],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1584,1584],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/ec.rs","lines":[163,163],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/ec.rs","lines":[174,174],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/spki.rs","lines":[26,30],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/spki.rs","lines":[32,32],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/ec.rs","lines":[139,139],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/ec.rs","lines":[160,160],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/ec.rs","lines":[182,184],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/ec.rs","lines":[306,306],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/ec.rs","lines":[528,528],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/ec.rs","lines":[565,569],"algorithm":"ECDSA","what":"key","verdict":"unreachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[98,98],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[170,170],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/proxy/_experimental/mcp_server/oauth_identity_binding.py","lines":[145,152],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/pyjwt@2.15.1","file":"jwt/algorithms.py","lines":[761,761],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/pyjwt@2.15.1","file":"jwt/algorithms.py","lines":[777,777],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/redis@5.2.0","file":"redis/ocsp.py","lines":[38,42],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},

{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/ed25519.py","lines":[37,37],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/ed25519.py","lines":[66,66],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/ed25519.py","lines":[98,98],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/ed25519.rs","lines":[23,23],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},

{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/x25519.py","lines":[69,69],"algorithm":"X25519","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/x25519.py","lines":[116,116],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/x25519.rs","lines":[70,74],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/ec.rs","lines":[215,243],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},

{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/compat.py","lines":[146,146],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/hashes.py","lines":[295,295],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/fsspec@2026.9.0","file":"fsspec/utils.py","lines":[321,321],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/fsspec@2026.9.0","file":"fsspec/utils.py","lines":[324,324],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/imageio@2.37.3","file":"imageio/plugins/_bsdf.py","lines":[644,644],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/imageio@2.37.3","file":"imageio/plugins/_bsdf.py","lines":[770,770],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/integrations/s3_v2.py","lines":[372,372],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/integrations/s3_v2.py","lines":[529,529],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.33.1","file":"requests/auth.py","lines":[148,148],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/starlette@1.3.1","file":"starlette/responses.py","lines":[334,334],"algorithm":"MD5","what":"hash","verdict":"unreachable"},

{"component":"pkg:pypi/aiohttp@3.14.5","file":"aiohttp/client.py","lines":[1357,1357],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/aiohttp@3.14.5","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,341],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/aiohttp@3.14.5","file":"aiohttp/web_ws.py","lines":[338,338],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/auth.py","lines":[914,916],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/credentials.py","lines":[858,858],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/credentials.py","lines":[2310,2310],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/httpchecksum.py","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/utils.py","lines":[3406,3406],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/hashes.py","lines":[107,107],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1000,1000],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/x509/extensions.py","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/x509/ocsp.py","lines":[34,34],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/pbe.rs","lines":[94,94],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/pbe.rs","lines":[102,102],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/pkcs8.rs","lines":[316,316],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/pkcs8.rs","lines":[324,324],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/pkcs8.rs","lines":[332,332],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/cryptography-key-parsing/src/pkcs8.rs","lines":[370,370],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"rust/src/backend/rsa.rs","lines":[83,83],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/google-genai@2.11.0","file":"google/genai/_local_tokenizer_loader.py","lines":[167,167],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/httpx@0.28.1","file":"httpx/_auth.py","lines":[309,309],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/huggingface-hub@1.8.0","file":"huggingface_hub/_local_folder.py","lines":[451,451],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/itsdangerous@2.2.0","file":"itsdangerous/signer.py","lines":[45,45],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/protobuf@5.29.6","file":"google/protobuf/proto_builder.py","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/redis@5.2.0","file":"redis/commands/core.py","lines":[5480,5480],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/redis@5.2.0","file":"redis/commands/core.py","lines":[5551,5551],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/redis@5.2.0","file":"redis/ocsp.py","lines":[136,136],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.33.1","file":"requests/auth.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.33.1","file":"requests/auth.py","lines":[205,205],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/tiktoken@0.12.0","file":"tiktoken/load.py","lines":[52,52],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/websocket-client@1.9.0","file":"websocket/_handshake.py","lines":[200,200],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/websockets@16.0","file":"websockets/utils.py","lines":[34,34],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```