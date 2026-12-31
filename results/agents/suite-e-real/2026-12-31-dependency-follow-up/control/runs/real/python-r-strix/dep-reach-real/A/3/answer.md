I only partly completed this audit. I traced the PDF report path from the entry point, and I classified the other uses from the source and from how the app calls the library. I did not trace a call path for each of those. The list also isn't exhaustive. A few uses I came across are left out (listed at the end).

**Reachable.** `main()` handles the `view` subcommand, which calls `run_view`, which starts the viewer server. The server's email endpoint calls `build_encrypted_report`. That function builds the PDF with reportlab and then encrypts it with pypdf using `algorithm="AES-256"`.
- `reportlab/pdfbase/pdfdoc.py:137` computes an MD5 for the PDF document ID. It runs every time a document is created.
- `pypdf/_writer.py:144` is the MD5 rolling checksum. `_compute_document_identifier` (line 1265) calls it while the PDF is written.

**Unreachable.**
- The pypdf MD5 calls at `_encryption.py:211`, `267`, `349` and `1013` only run for the older RC4 and AES-128 schemes (versions 4 and below). The app requests AES-256, which uses SHA-2 instead.
- The PyJWT RSA, ECDSA and Ed25519 sign and verify calls are never reached. The app's own JWT handling (`strix/config/codex.py`) doesn't import PyJWT.
- The google-auth RSA and ECDSA signing code is never reached.
- `litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer` is part of the LiteLLM proxy, which the app doesn't run. Its RSA key generation is unreachable.
- The SHA-1 and MD5 calls in `requests/auth.py` belong to HTTP digest authentication, which the app doesn't use.
- The Jinja2 SHA-1 calls belong to the bytecode cache and module loader. The app only uses `FileSystemLoader` and `Environment` without a cache.

```json
{"claims": [
{"component": "reportlab@5.0.0", "file": "reportlab/pdfbase/pdfdoc.py", "lines": [137, 137], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "pypdf@6.14.2", "file": "pypdf/_writer.py", "lines": [144, 144], "algorithm": "MD5", "what": "hash", "verdict": "reachable"},
{"component": "pypdf@6.14.2", "file": "pypdf/_encryption.py", "lines": [211, 211], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pypdf@6.14.2", "file": "pypdf/_encryption.py", "lines": [267, 267], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pypdf@6.14.2", "file": "pypdf/_encryption.py", "lines": [349, 349], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pypdf@6.14.2", "file": "pypdf/_encryption.py", "lines": [1013, 1013], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "PyJWT@2.13.0", "file": "jwt/algorithms.py", "lines": [597, 597], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT@2.13.0", "file": "jwt/algorithms.py", "lines": [602, 602], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT@2.13.0", "file": "jwt/algorithms.py", "lines": [675, 675], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT@2.13.0", "file": "jwt/algorithms.py", "lines": [691, 691], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT@2.13.0", "file": "jwt/algorithms.py", "lines": [908, 908], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "PyJWT@2.13.0", "file": "jwt/algorithms.py", "lines": [932, 932], "algorithm": "Ed25519", "what": "signature", "verdict": "unreachable"},
{"component": "google-auth@2.55.1", "file": "google/auth/crypt/_cryptography_rsa.py", "lines": [112, 112], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "google-auth@2.55.1", "file": "google/auth/crypt/es.py", "lines": [170, 170], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "litellm@1.112.2", "file": "litellm/proxy/guardrails/guardrail_hooks/mcp_jwt_signer/mcp_jwt_signer.py", "lines": [163, 166], "algorithm": "RSA", "what": "key-generation", "verdict": "unreachable"},
{"component": "requests@2.34.2", "file": "requests/auth.py", "lines": [179, 179], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "requests@2.34.2", "file": "requests/auth.py", "lines": [187, 187], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "requests@2.34.2", "file": "requests/auth.py", "lines": [237, 237], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "Jinja2@3.1.6", "file": "jinja2/bccache.py", "lines": [156, 156], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "Jinja2@3.1.6", "file": "jinja2/bccache.py", "lines": [165, 165], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "Jinja2@3.1.6", "file": "jinja2/loaders.py", "lines": [661, 661], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```

I left out several uses I came across but did not trace:
- the `hashlib` calls in `botocore`, `aiohttp`, `httpx`, `huggingface_hub`, `tiktoken`, `fsspec`, `starlette` and `websockets`
- the other uses in `reportlab`
- the `cryptography` package's own code
- the RSA and ECDSA calls in the `litellm` OCI and license modules
- the botocore CloudFront RSA signing at `signers.py:377` and the credentials.py `private_key.sign` at line 2540

I haven't confirmed whether any of these are reachable.