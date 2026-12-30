I could classify only some of the uses. The inventory marks each finding reachable, unreachable or unknown, and the claims below cover only the first two. Many findings are marked "unknown", meaning the scanner found no call path either way, and I left them out. These include these sets of calls:

- The Rust calls in `cryptography`.
- Most ECDSA, Ed25519 and ECDH calls in `cryptography`, `pyjwt` and `google-auth`.
- The `litellm` JWT verification.
- The `redis` OCSP verification.
- The RSA signing and verification in `pyjwt` and `google-auth`.
- The `hashlib` MD5 and SHA-1 calls in `botocore`, `aiohttp`, `fsspec`, `httpx`, `redis`, `websockets` and others.

I had no tool to read source files, so I could not settle those cases. The verdicts below are the scanner's, and I did not trace the call paths myself.

**Reachable from `app.launcher:main`**
- **`cryptography` (`hazmat/_oid.py`, lines 133, 134, 135, 144 and 153).** The hash objects `MD5` and `SHA1` are created through the chain `google.genai Client.__init__` → `google.auth._default.default` → `_get_gce_credentials`.
- **`google-auth` (`crypt/_cryptography_rsa.py` line 34 and `crypt/es.py` line 37).** These create RSA PKCS1v15 padding, through the same chain.
- **`streamlit` (`util.py` line 84).** MD5 through `calc_hash` and `create_fast_hasher`.
- **`litellm` (`get_model_cost_map.py` line 58).** SHA-1 through `git_blob_id`.

**Never called (unreachable)**
- **`cryptography`:** RSA padding, decrypt, key generation and SSH certificate sign and verify calls. It also has DSA key generation, ECDSA in SSH, X25519 exchange, and the `MD5` and `SHA1` classes.
- **`litellm`:** RSA key generation, JWT RSA signing and MD5 in `s3_v2`.
- **`requests`:** MD5 and SHA-1 in digest auth.
- **`jinja2`, `aiohttp`, `protobuf`, `itsdangerous`, `imageio`, `botocore` and `google-genai`:** the MD5 or SHA-1 calls listed in the claims.

```json
{"claims": [
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[133,133],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[134,134],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[135,135],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[144,144],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[153,153],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/_cryptography_rsa.py","lines":[34,34],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[37,37],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"pkg:pypi/streamlit@1.66.1","file":"streamlit/util.py","lines":[84,84],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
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
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/padding.py","lines":[19,19],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/padding.py","lines":[81,81],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/rsa.py","lines":[20,20],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/rsa.py","lines":[164,164],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/pkcs7.py","lines":[202,202],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1006,1011],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1602,1604],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/proxy/_experimental/mcp_server/outbound_credentials/session_token.py","lines":[422,427],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[155,158],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/dsa.py","lines":[166,166],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/dsa.py","lines":[175,175],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[994,996],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1584,1584],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/x25519.py","lines":[116,116],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"}
]}
```