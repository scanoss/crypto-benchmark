Of the 793 findings, I could check the reachability of only some. I give a verdict on those and leave out the rest. Two caveats apply to the "reachable" list. `main` reaches dependency code only through the `cli` subcommand, because `webui` starts Streamlit as a separate subprocess. And I confirmed the jwt, litellm and google-genai paths by reading the app code. The other "reachable" entries rest on the scanner's own call chains.

**Reachable**
- **jwt RS256 verify** (`jwt/algorithms.py` 688): the app's `chatgpt_auth._verify_identity` calls `jwt.decode(..., algorithms=["RS256"])`. `llm.py` reaches that through `chatgpt_oauth` and `chatgpt_auth.credentials`, which refreshes the token.
- **google-auth `PKCS1v15` constants** (`_cryptography_rsa.py:34`, `es.py:37`): the scanner traces `genai.Client` through `load_auth` and `google.auth.default`.
- **cryptography `_oid.py`** (MD5 and SHA-1 signature-OID table entries): the scanner traces these to the same google-genai chain.
- **litellm SHA-1** (`get_model_cost_map.py:58`): the scanner traces it to the litellm import that the app's litellm adapter triggers.
- **streamlit MD5** (`util.py:84`): this is the scanner's verdict only. I did not trace it, and Streamlit itself runs in a subprocess.

**Unreachable** are the findings the scanner marked unreachable. I did not re-check these.
- **RSA**
  - cryptography `padding.py`, `rsa.py`, `pkcs7.py` and `ssh.py`
  - litellm `session_token.py` and `mcp_jwt_signer.py`
- **DSA:** cryptography `dsa.py`.
- **EC:** cryptography `ssh.py`, ECDSA sign and verify.
- **X25519:** cryptography `x25519.py` exchange.
- **MD5:** `botocore/compat.py`, cryptography `hashes.py`, `imageio/_bsdf.py`, litellm `s3_v2.py` and `requests/auth.py`.
- **SHA-1:** aiohttp, cryptography, google-genai, itsdangerous, jinja2, protobuf and requests.

**Left out:** about 400 findings have an "unknown" reachability, including the Ed25519, Ed448, ECDH, rust-backend, pyjwt ECDSA and redis OCSP ones. I did not trace them, so they have no claim. The scanner's "unreachable" and "reachable" labels are the only basis for those verdicts. Some "unknown" findings may be reachable.

```json
{"claims": [
{"component":"pkg:pypi/pyjwt@2.15.1","file":"jwt/algorithms.py","lines":[688,688],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/_cryptography_rsa.py","lines":[34,34],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[37,37],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[133,133],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[134,134],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[135,135],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[144,144],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[153,153],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/streamlit@1.66.1","file":"streamlit/util.py","lines":[84,84],"algorithm":"MD5","what":"hash","verdict":"reachable"},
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
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/asymmetric/x25519.py","lines":[116,116],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/hashes.py","lines":[295,295],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/imageio@2.37.3","file":"imageio/plugins/_bsdf.py","lines":[770,770],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/integrations/s3_v2.py","lines":[372,372],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/integrations/s3_v2.py","lines":[529,529],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.33.1","file":"requests/auth.py","lines":[148,148],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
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
{"component":"pkg:pypi/requests@2.33.1","file":"requests/auth.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.33.1","file":"requests/auth.py","lines":[205,205],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```