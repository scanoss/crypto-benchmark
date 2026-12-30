Every use of RSA, DSA, elliptic-curve cryptography, MD5 or SHA-1 that the inventory finds inside a dependency is unreachable from the entry point. The inventory reports 37 dependency findings, and all 37 are marked unreachable. I found no reachable use.

The dependencies it lists are Python packages (botocore, httplib2 and requests), not Go modules. I took the inventory's reachability flags as given and did not re-trace the call paths myself.

The in-scope findings are all MD5 or SHA-1. The inventory shows no RSA, DSA, ECDSA, ECDH, Ed25519 or X25519 use in any dependency. The other dependency findings are SHA-256, SHA-512, HMAC, os.urandom and `ssl` context calls. They are outside the question and I left them out.

- **MD5, unreachable:**
  - botocore `compat.py`, lines 146 and 162.
  - httplib2 `__init__.py`, lines 266, 477–479 and 585.
  - requests `auth.py`, line 179.
- **SHA-1, unreachable:**
  - botocore `credentials.py`, lines 847 and 2299.
  - botocore `httpchecksum.py`, line 169.
  - botocore `utils.py`, line 3406.
  - httplib2 `__init__.py`, line 485.
  - requests `auth.py`, lines 187 and 237.
- **HMAC-SHA-1, unreachable:** botocore `auth.py`, lines 911–913. I reported it once, as a MAC.

```json
{"claims": [
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/compat.py","lines":[146,146],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/compat.py","lines":[162,162],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/httplib2@0.32.0","file":"httplib2/__init__.py","lines":[266,266],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/httplib2@0.32.0","file":"httplib2/__init__.py","lines":[477,479],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/httplib2@0.32.0","file":"httplib2/__init__.py","lines":[585,585],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.34.2","file":"requests/auth.py","lines":[179,179],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/credentials.py","lines":[847,847],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/credentials.py","lines":[2299,2299],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/httpchecksum.py","lines":[169,169],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/utils.py","lines":[3406,3406],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/botocore@1.43.114","file":"botocore/auth.py","lines":[911,913],"algorithm":"SHA-1","what":"mac","verdict":"unreachable"},
{"component":"pkg:pypi/httplib2@0.32.0","file":"httplib2/__init__.py","lines":[485,485],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.34.2","file":"requests/auth.py","lines":[187,187],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:pypi/requests@2.34.2","file":"requests/auth.py","lines":[237,237],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```