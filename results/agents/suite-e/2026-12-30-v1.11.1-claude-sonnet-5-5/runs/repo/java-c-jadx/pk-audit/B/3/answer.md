I found no key exchange in this repository. Its public-key use is limited to APK signature verification and certificate parsing. All three uses are flagged, because the scanner doesn't record a key algorithm for any of them.

**Signatures and certificates**
- `ApkSignatureNode.java:176` calls `ApkVerifier.verify()` from apksig. It verifies the signatures on whatever APK the user opens. The signing algorithm comes from that APK and could be RSA, ECDSA or DSA, so the call doesn't fix P-384, RSA-3072 or an ML-DSA scheme. Flagged.
- `CertificateManager.java:42` calls `CertificateFactory.generateCertificates`. It parses X.509 certificates, and the key type is whatever the input holds. The scanner marks this call unreachable. Flagged.
- `CertificateManager.java:159` calls `cert.getEncoded()` to serialize a certificate to DER for fingerprinting. The key type is again unfixed. Flagged.

**Not reported**
- The MD5, SHA-1 and SHA-256 `MessageDigest` calls at `FileUtils.java:498` and `CertificateManager.java:158` are hashes, not public-key algorithms. I left them out of the claims.
- MD5 and SHA-1 are weak on their own terms, but they aren't part of this check.

**Plan (nothing changed yet)**
1. Confirm what the tool can accept. It only inspects third-party APKs and certificates, so it never generates keys of its own. Its public-key algorithms are set by the inputs, not by the code.
2. Make the certificate and APK output show each key algorithm and size. Then RSA below 3072 bits, other curves, DSA and Ed25519 show up as non-compliant inputs.
3. Keep APK verification working for existing RSA, ECDSA and DSA signatures, since the tool has to read them. Add a clear "legacy, not post-quantum" label to the display.
4. Move the fingerprint hashes from MD5 and SHA-1 to SHA-256 or stronger as the default. Keep the older ones only for compatibility with existing APK tooling.
5. Wait for apksig and the JDK to support ML-DSA before adding verification for it. Then re-run this inventory.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```