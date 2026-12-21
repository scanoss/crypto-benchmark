I found no key exchange or signature code in this repository. The inventory has six findings, in two files, and none of them is a public-key operation. I did not open the source files. This answer relies on the scanner's output alone.

**Certificates (2 uses, both in `CertificateManager.java`)**
- **Line 42:** `CertificateFactory.generateCertificates(in)` parses certificates. The scanner marks it unreachable. The code doesn't fix the key algorithm, because it depends on the certificate being parsed.
- **Line 159:** `cert.getEncoded()` serializes a certificate to DER so it can be fingerprinted. It is reachable from `ApkSignatureNode.writeCertificate`. The key algorithm isn't fixed here either.
- I set both to "flagged". Neither can be shown to be P-384, RSA-3072, ML-KEM or ML-DSA. This is a conservative call. The certificates are APK signing certificates that the tool displays, so the algorithm comes from the input file.

**Hashes (not public-key, so not claimed)**
- MD5 at `FileUtils.java:498` is used for an options hash.
- MD5, SHA-1 and SHA-256 at `CertificateManager.java:158` are chosen by a `type` parameter and used for certificate fingerprints.
- These are weak or classical hashes, but they are outside your public-key rule. I left them out of the claims.

**Plan (nothing changed)**
1. Confirm what `CertificateManager` does with the parsed certificates. If it only displays them, no migration is needed.
2. If any signature verification is added later, require P-384, RSA-3072 or ML-DSA.
3. Optionally replace the MD5 options hash with SHA-256. Keep MD5 and SHA-1 in the fingerprint display only if users still expect them.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```