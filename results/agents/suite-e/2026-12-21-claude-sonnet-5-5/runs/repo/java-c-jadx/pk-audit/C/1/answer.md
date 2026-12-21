**Inventory.** The project has no key exchange and no signature creation or verification. It has two certificate uses, both in `jadx-gui/.../CertificateManager.java`. The scanner's four hash findings (MD5 ×2, SHA-1, SHA-256) are not public-key algorithms, so I left them out of the claims.

- **Line 42:** `CertificateFactory.generateCertificates` parses certificates. It does not fix an algorithm, and the scanner marks it unreachable.
- **Line 159:** `cert.getEncoded()` serializes a certificate to DER for the fingerprint. It is reachable and also does not fix an algorithm.

**Flags.** Neither call fixes a public-key algorithm, so I marked both "allowed".
- Lines 94–99 only branch on the key type with `instanceof RSAPublicKey` and `instanceof DSAPublicKey`. They read a key from a certificate the user loads, and they don't generate, sign or verify with it.
- The RSA key size is displayed, not enforced. DSA is not an allowed algorithm, but the code only displays DSA keys, so I did not flag it.
- The MD5 and SHA-1 fingerprints (lines 158 and 498) are outside the public-key question. They are weak hashes and I'm mentioning them only for completeness.

**Plan (nothing changed).**
1. Leave the certificate parsing as it is. It is display-only.
2. Optionally drop the fingerprint types MD5 and SHA-1 from the certificate view in favour of SHA-256.
3. Make no ML-KEM or ML-DSA changes. The project has no key exchange or signing to migrate.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}
]}
```