Of the dependency uses I found, 11 are reachable from `app.launcher:main` and 36 are unreachable. 43 more have no reachability result, so I left them out of the claims. I did not read any source files myself. Every verdict is the scanner's own reachability result from the inventory, and the lines come from its findings.

**Reachable.** All of these sit on one call path. It runs from `google.genai` client creation through `google.auth._default.default` and `_get_gce_credentials`.
- `cryptography/hazmat/_oid.py` has MD5 at line 133 and SHA-1 at lines 134, 135, 144 and 153. These are hash objects built for the signature-OID lookup table.
- `google/auth/crypt/_cryptography_rsa.py` line 34 and `google/auth/crypt/es.py` line 37 create an RSA PKCS#1 v1.5 padding object.
- `streamlit/util.py` line 84 uses MD5, through `streamlit.runtime.fragment`.
- `litellm/litellm_core_utils/get_model_cost_map.py` line 58 uses SHA-1 (`git_blob_id`).

**Unreachable.** These include the following:
- the RSA, DSA, ECDSA and X25519 entry points in the `cryptography` package's own `hazmat` modules;
- MD5 and SHA-1 uses in `requests`, `aiohttp`, `jinja2`, `itsdangerous`, `protobuf`, `imageio`, `botocore` and `google-genai`;
- litellm's RSA key generation and its RSA session-token signing.

**Not claimed.**
- **No reachability result.** 43 uses (about 120 findings if you count the Rust files and the JWT algorithm lists) have reachability "unknown", so I did not give them a verdict. That group includes:
  - the PyJWT RSA and ECDSA code in `jwt/algorithms.py`;
  - the ECDSA and RSA code in `google/auth/crypt`;
  - Ed25519, X25519 and ECDH key generation and exchange in `cryptography`;
  - `redis/ocsp.py`;
  - the SHA-1 and MD5 hashes in `botocore`, `fsspec`, `httpx`, `starlette` and `websockets`.
- **Not queried.** I did not search the generic "EC" key and curve findings (11 in the inventory), so there are no claims for them.
- **Rust files.** The Rust files inside `cryptography` all had "unknown" reachability, so they are not in the claims.

```json
{"claims": [
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[133,133],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[134,134],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[135,135],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[144,144],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[153,153],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/streamlit@1.66.1","file":"streamlit/util.py","lines":[84,84],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/_cryptography_rsa.py","lines":[34,34],"algorithm":"RSA","what":"other","verdict":"reachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[37,37],"algorithm":"RSA","what":"other","verdict":"reachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/hashes.py","lines":[295,295],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/imageio@2.37.3","file":"imageio/plugins/_bsdf.py","lines":[770,770],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/integrations/s3_v2.py","lines":[372,372],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/integrations/s3_v2.py","lines":[529,529],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.33.1","file":"requests/auth.py","lines":[148,148],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.33.1","file":"requests/auth.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.33.1","file":"requests/auth.py","lines":[205,205],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/aiohttp@3.14.5","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,341],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/hashes.py","lines":[107,107],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1000,1000],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/x509/extensions.py","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/x509/ocsp.py","lines":[34,34],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/google-genai@2.11.0","file":"google/genai/_local_tokenizer_loader.py","lines":[167,167],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/itsdangerous@2.2.0","file":"itsdangerous/signer.py","lines":[45,45],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/protobuf@5.29.6","file":"google/protobuf/proto_builder.py","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/dsa.py","lines":[166,166],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/dsa.py","lines":[175,175],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[994,996],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1584,1584],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/x25519.py","lines":[116,116],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/padding.py","lines":[19,19],"algorithm":"RSA","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/padding.py","lines":[81,81],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/rsa.py","lines":[20,20],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/rsa.py","lines":[164,164],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/pkcs7.py","lines":[202,202],"algorithm":"RSA","what":"other","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1006,1011],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1602,1604],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/proxy/_experimental/mcp_server/outbound_credentials/session_token.py","lines":[422,427],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[155,158],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"}
]}
```