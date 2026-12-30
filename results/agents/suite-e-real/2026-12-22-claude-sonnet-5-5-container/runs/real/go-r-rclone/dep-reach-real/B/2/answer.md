All the MD5 and SHA-1 uses I found in the dependencies are unreachable from the application's entry point. The inventory has no dependency-level findings for RSA, DSA, ECDSA, ECDH, Ed25519 or X25519.

The dependencies in the inventory are three Python packages: botocore, httplib2 and requests. I did not see any Go dependency source through the tools. The scanner marks every one of its 37 dependency findings as unreachable. I relied on that marking and did not trace the call paths myself.

**MD5**
- `botocore/compat.py`, lines 146 and 162.
- `httplib2/__init__.py`, lines 266, 477–479 and 585.
- `requests/auth.py`, line 179.

**SHA-1**
- `botocore/credentials.py`, lines 847 and 2299.
- `botocore/httpchecksum.py`, line 169.
- `botocore/utils.py`, line 3406.
- `botocore/auth.py`, lines 911–913. This is HMAC with SHA-1. The scanner listed it twice, and I report it once.
- `httplib2/__init__.py`, line 485.
- `requests/auth.py`, lines 187 and 237.

```json
{"claims": [
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/compat.py","lines":[146,146],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/credentials.py","lines":[847,847],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/credentials.py","lines":[2299,2299],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/httpchecksum.py","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/utils.py","lines":[3406,3406],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/auth.py","lines":[911,913],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"pkg:pypi/httplib2@0.32.0","file":"httplib2/__init__.py","lines":[266,266],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/httplib2@0.32.0","file":"httplib2/__init__.py","lines":[477,479],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/httplib2@0.32.0","file":"httplib2/__init__.py","lines":[485,485],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/httplib2@0.32.0","file":"httplib2/__init__.py","lines":[585,585],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.34.2","file":"requests/auth.py","lines":[179,179],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.34.2","file":"requests/auth.py","lines":[187,187],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.34.2","file":"requests/auth.py","lines":[237,237],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```