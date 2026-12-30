**Plan (nothing changed):** This audit only reads the code. If you want the flagged items fixed, I'd do it in this order:
1. Drop the DSA branch, or keep it display-only.
2. Show a warning next to MD5 and SHA-1 fingerprints.

**Inventory**

The project is jadx, a decompiler. It does no key exchange, signing, signature verification or key generation. Its only cryptography is in two places.

- **Certificate parsing** (`jadx-gui/.../CertificateManager.java:41`): `CertificateFactory.getInstance("X.509")` parses certificates found in APKs. No public-key algorithm is fixed at this call, so I marked it allowed.
- **Public key and signature display** (`CertificateManager.java:92-123`): the code only reads a certificate's public key and signature algorithm name for display. It checks for RSA and DSA keys and prints their parameters.
  - **RSA:** RSA keys are shown at any size. This is display only, not a use of RSA. The key size isn't fixed in code, so I made no claim.
  - **DSA:** DSA is not on your allowed list, so it would be flagged. It is also only displayed (`DSAPublicKey` cast, no crypto call). I made no claim for it because it isn't a call that performs a cryptographic operation.
- **Hashes:** these aren't public-key algorithms, so I marked them allowed.
  - `CertificateManager.java:158` computes certificate fingerprints with `MessageDigest.getInstance(type)`. It is called with MD5, SHA-1 and SHA-256 (lines 83-85). The algorithm is a variable, so I recorded it as unknown.
  - `jadx-core/.../FileUtils.java:498` uses `MessageDigest.getInstance("MD5")`. MD5 is weak for security, but this isn't a public-key use.

**Flagged public-key uses:** none that I saw as a call. The DSA and RSA mentions are display-only type checks.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 158], "algorithm": "unknown", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 498], "algorithm": "MD5", "what": "hash", "verdict": "allowed"}
]}
```