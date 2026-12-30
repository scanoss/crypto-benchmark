I found no RSA, DSA, elliptic-curve, MD5 or SHA-1 use that the application reaches from its entry point. The scanner marks every MD5 and SHA-1 use as unreachable, and it reports no RSA, DSA, ECDSA, ECDH, Ed25519 or X25519 use at all.

The inventory doesn't match the scope you described. All 37 dependency findings are Python packages (botocore, httplib2, requests), not Go modules under `deps/`. I could only query the inventory, so I didn't check this against the source. The answer below is therefore only what the scanner reports.

**Unreachable MD5 and SHA-1 uses:**
- **botocore 1.43.114:**
  - MD5 in `botocore/compat.py`, lines 146 and 162.
  - SHA-1 in `botocore/credentials.py`, lines 847 and 2299.
  - SHA-1 in `botocore/httpchecksum.py`, line 169.
  - SHA-1 in `botocore/utils.py`, line 3406.
  - HMAC with SHA-1 in `botocore/auth.py`, lines 911–913.
- **httplib2 0.32.0:** MD5 in `httplib2/__init__.py` at line 266, lines 477–479 and line 585. SHA-1 in the same file at line 485.
- **requests 2.34.2:** MD5 in `requests/auth.py` at line 179. SHA-1 in the same file at lines 187 and 237.

I made one claim for the HMAC-SHA-1 use at lines 911–913. The scanner lists it twice, once as HMAC and once as HMAC-SHA-1.

```json
{"claims": [
{"component": "pkg:pypi/botocore@1.43.114", "file": "botocore/compat.py", "lines": [146, 146], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/botocore@1.43.114", "file": "botocore/compat.py", "lines": [162, 162], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/botocore@1.43.114", "file": "botocore/credentials.py", "lines": [847, 847], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/botocore@1.43.114", "file": "botocore/credentials.py", "lines": [2299, 2299], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/botocore@1.43.114", "file": "botocore/httpchecksum.py", "lines": [169, 169], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/botocore@1.43.114", "file": "botocore/utils.py", "lines": [3406, 3406], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/botocore@1.43.114", "file": "botocore/auth.py", "lines": [911, 913], "algorithm": "SHA-1", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:pypi/httplib2@0.32.0", "file": "httplib2/__init__.py", "lines": [266, 266], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/httplib2@0.32.0", "file": "httplib2/__init__.py", "lines": [477, 479], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/httplib2@0.32.0", "file": "httplib2/__init__.py", "lines": [485, 485], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/httplib2@0.32.0", "file": "httplib2/__init__.py", "lines": [585, 585], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/requests@2.34.2", "file": "requests/auth.py", "lines": [179, 179], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/requests@2.34.2", "file": "requests/auth.py", "lines": [187, 187], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/requests@2.34.2", "file": "requests/auth.py", "lines": [237, 237], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```