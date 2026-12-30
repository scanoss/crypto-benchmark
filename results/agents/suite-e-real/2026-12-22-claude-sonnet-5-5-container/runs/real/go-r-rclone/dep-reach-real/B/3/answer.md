The inventory lists no RSA, DSA, elliptic-curve, Ed25519 or X25519 uses in any dependency. It does list MD5 and SHA-1 uses. The scanner marks all of them unreachable from the entry point, so I found no reachable use.

I did not check the source or the call graph myself. The reachability verdicts are the scanner's.

The inventory describes Python packages (botocore, httplib2, requests), not Go modules under `deps/`. That doesn't match your description of a Go application. I reported what the tool shows, but you may want to confirm that the inventory belongs to this project.

All of these uses are unreachable:
- **botocore 1.43.114**
  - SHA-1 in `botocore/credentials.py`, lines 847 and 2299.
  - SHA-1 in `botocore/httpchecksum.py`, line 169.
  - SHA-1 in `botocore/utils.py`, line 3406.
  - HMAC with SHA-1 in `botocore/auth.py`, lines 911–913.
  - MD5 in `botocore/compat.py`, lines 146 and 162.
- **httplib2 0.32.0**
  - MD5 in `httplib2/__init__.py`, lines 266, 477–479 and 585.
  - SHA-1 in `httplib2/__init__.py`, line 485.
- **requests 2.34.2**
  - MD5 in `requests/auth.py`, line 179.
  - SHA-1 in `requests/auth.py`, lines 187 and 237.

```json
{"claims": [
{"component": "pkg:pypi/botocore@1.43.114", "file": "botocore/auth.py", "lines": [911, 913], "algorithm": "SHA-1", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:pypi/botocore@1.43.114", "file": "botocore/compat.py", "lines": [146, 146], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/botocore@1.43.114", "file": "botocore/compat.py", "lines": [162, 162], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/botocore@1.43.114", "file": "botocore/credentials.py", "lines": [847, 847], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/botocore@1.43.114", "file": "botocore/credentials.py", "lines": [2299, 2299], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/botocore@1.43.114", "file": "botocore/httpchecksum.py", "lines": [169, 169], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/botocore@1.43.114", "file": "botocore/utils.py", "lines": [3406, 3406], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/httplib2@0.32.0", "file": "httplib2/__init__.py", "lines": [266, 266], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/httplib2@0.32.0", "file": "httplib2/__init__.py", "lines": [477, 479], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/httplib2@0.32.0", "file": "httplib2/__init__.py", "lines": [485, 485], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/httplib2@0.32.0", "file": "httplib2/__init__.py", "lines": [585, 585], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/requests@2.34.2", "file": "requests/auth.py", "lines": [179, 179], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/requests@2.34.2", "file": "requests/auth.py", "lines": [187, 187], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:pypi/requests@2.34.2", "file": "requests/auth.py", "lines": [237, 237], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"}
]}
```