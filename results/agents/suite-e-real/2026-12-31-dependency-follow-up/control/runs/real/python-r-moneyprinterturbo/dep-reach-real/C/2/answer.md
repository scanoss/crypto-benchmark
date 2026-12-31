I could only partly answer this. The scanner gave a reachability verdict for some findings and "unknown" for about 400 others, and I did not trace those by hand. The list below has only the findings the scanner resolved to "reachable" or "unreachable".

I did not open the dependency source files. Each line number comes from the scanner's inventory, and each verdict is the scanner's call-graph result.

Some limits on what the list covers:
- **Unresolved findings are left out.** That includes every pyjwt, redis OCSP, botocore and aiohttp use, and the Rust code inside `cryptography`. The scanner's own call chains for some of these (for example `jwt.decode`) reach no further than the dependency.
- **Class-definition entries are left out.** Some `cryptography` findings point at a class or function definition, such as `padding.py:19`, `dsa.py:166` and `hashes.py:107`. Those are not call sites.
- **Two calls into `cryptography` are not "reachable" because of the entry point.** `launcher.py` only runs a subprocess for Streamlit, or calls `app.cli`. The scanner's reachable paths come from the application's own Gemini and LLM code, not from the launcher itself. For example, the scanner traces `google.genai.client.Client.__init__` down to `google.auth._default.default`, and from there to `cryptography`. I took the scanner's word on these.
- **Two groups are borderline.** The `_oid.py` entries are `hashes.MD5()` and `hashes.SHA1()` objects built in a lookup table. The `google/auth/crypt` entries are a module-level `padding.PKCS1v15()`. Both are reported as the scanner marked them.

**Reachable (scanner call path from the application):**
- `cryptography/hazmat/_oid.py`: MD5 at line 133, and SHA-1 at lines 134, 135, 144 and 153.
- `google/auth/crypt/_cryptography_rsa.py:34` and `google/auth/crypt/es.py:37`: RSA PKCS1v15 padding.
- `litellm/litellm_core_utils/get_model_cost_map.py:58`: SHA-1.
- `streamlit/util.py:84`: MD5.

**Unreachable (never called):**
- `cryptography`, `serialization/ssh.py`: RSA verify (1006–1011), RSA sign (1602–1604), ECDSA verify (994–996), ECDSA sign (1584), SHA-1 (1000).
- `cryptography/x509/extensions.py:72`: SHA-1.
- `litellm`: RSA JWT signing in `session_token.py` (422–427), RSA key generation in `mcp_jwt_signer.py` (155–158), and MD5 in `s3_v2.py` (372 and 529).
- `botocore/compat.py:162`: MD5.
- `imageio/plugins/_bsdf.py:770`: MD5.
- `requests/auth.py`: MD5 (148) and SHA-1 (156 and 205).
- `aiohttp/client_middleware_digest_auth.py:332-341`: SHA-1.
- `google/genai/_local_tokenizer_loader.py:167`: SHA-1.
- `itsdangerous/signer.py:45`: SHA-1.
- `jinja2/bccache.py` (156 and 165) and `jinja2/loaders.py:661`: SHA-1.
- `google/protobuf/proto_builder.py:68`: SHA-1.

```json
{"claims": [
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[133,133],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[134,134],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[135,135],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[144,144],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/_oid.py","lines":[153,153],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/_cryptography_rsa.py","lines":[34,34],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"pkg:pypi/google-auth@2.55.2","file":"google/auth/crypt/es.py","lines":[37,37],"algorithm":"RSA","what":"signature","verdict":"reachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/litellm_core_utils/get_model_cost_map.py","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/streamlit@1.66.1","file":"streamlit/util.py","lines":[84,84],"algorithm":"MD5","what":"hash","verdict":"reachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1006,1011],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1602,1604],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[994,996],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1584,1584],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/hazmat/primitives/serialization/ssh.py","lines":[1000,1000],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/cryptography@50.0.2","file":"cryptography/x509/extensions.py","lines":[72,72],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/proxy/_experimental/mcp_server/outbound_credentials/session_token.py","lines":[422,427],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py","lines":[155,158],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/integrations/s3_v2.py","lines":[372,372],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/litellm@1.103.1","file":"litellm/integrations/s3_v2.py","lines":[529,529],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.121","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/imageio@2.37.3","file":"imageio/plugins/_bsdf.py","lines":[770,770],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.33.1","file":"requests/auth.py","lines":[148,148],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.33.1","file":"requests/auth.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.33.1","file":"requests/auth.py","lines":[205,205],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/aiohttp@3.14.5","file":"aiohttp/client_middleware_digest_auth.py","lines":[332,341],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/google-genai@2.11.0","file":"google/genai/_local_tokenizer_loader.py","lines":[167,167],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/itsdangerous@2.2.0","file":"itsdangerous/signer.py","lines":[45,45],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/bccache.py","lines":[156,156],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/bccache.py","lines":[165,165],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/jinja2@3.1.6","file":"jinja2/loaders.py","lines":[661,661],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/protobuf@5.29.6","file":"google/protobuf/proto_builder.py","lines":[68,68],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```