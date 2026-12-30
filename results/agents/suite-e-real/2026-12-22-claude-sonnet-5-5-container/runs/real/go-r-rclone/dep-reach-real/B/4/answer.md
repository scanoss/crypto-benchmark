The inventory lists no RSA, DSA, elliptic-curve, Ed25519 or X25519 uses in the dependencies. It does list MD5 and SHA-1 uses, and the scanner marks every one of them unreachable. I did not check these against the call graph or the source myself.

The dependencies in the inventory are Python packages (botocore, httplib2 and requests), not Go modules. I took the inventory as given and could not reconcile it with the Go scope you described. I did not use the other 37 − 15 = 22 dependency findings, which are SHA-256, SHA-512, HMAC, TLS contexts and random bytes, because they fall outside the algorithms you asked about.

**MD5 (all unreachable)**
- `botocore/compat.py`, lines 146 and 162.
- `httplib2/__init__.py`, lines 266, 477–479 and 585.
- `requests/auth.py`, line 179.

**SHA-1 (all unreachable)**
- `botocore/auth.py`, lines 911–913. This is HMAC with SHA-1. The inventory has two findings for it, and I reported them as one claim.
- `botocore/credentials.py`, lines 847 and 2299.
- `botocore/httpchecksum.py`, line 169.
- `botocore/utils.py`, line 3406.
- `httplib2/__init__.py`, line 485.
- `requests/auth.py`, lines 187 and 237.

```json
{"claims": [
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/compat.py","lines":[146,146],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/httplib2@0.32.0","file":"httplib2/__init__.py","lines":[266,266],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/httplib2@0.32.0","file":"httplib2/__init__.py","lines":[477,479],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/httplib2@0.32.0","file":"httplib2/__init__.py","lines":[585,585],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.34.2","file":"requests/auth.py","lines":[179,179],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/auth.py","lines":[911,913],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/credentials.py","lines":[847,847],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/credentials.py","lines":[2299,2299],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/httpchecksum.py","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/utils.py","lines":[3406,3406],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/httplib2@0.32.0","file":"httplib2/__init__.py","lines":[485,485],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.34.2","file":"requests/auth.py","lines":[187,187],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.34.2","file":"requests/auth.py","lines":[237,237],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```