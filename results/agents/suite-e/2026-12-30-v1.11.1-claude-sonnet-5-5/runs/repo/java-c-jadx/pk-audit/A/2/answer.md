I found no key exchange and no signing or verification calls in this project. Its public-key handling is a single file, `jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java`. That file reads X.509 certificates, such as an APK's signing certificate, and prints their details. I searched the Java sources for key generators, signature and key-agreement calls, ciphers, TLS contexts, key stores and MACs, and none turned up. I did not read every Java file in full.

**Inventory**
- **Certificate parsing (lines 41-42):** `CertificateFactory.getInstance("X.509")` followed by `generateCertificates`. The certificate's own algorithm is not fixed by the call, so it is reported as "unknown". I marked it allowed because it names no algorithm.
- **RSA public key (lines 94-95, 103-111):** the code reads an RSA key's exponent and modulus. The key size is not fixed, so I marked it allowed, since nothing here picks a non-3072 size. The key size itself depends on the input certificate.
- **DSA public key (lines 97-98, 116-122):** the code reads a DSA key's Y value. DSA is not on the allowed list, so I flagged it.
- **Signature algorithm (lines 75-76):** `getSigAlgName` and `getSigAlgOID` only display the certificate's signature algorithm. They do not verify anything, so I did not count them as a use.
- **Hashes (not claimed):** the fingerprints use MD5, SHA-1 and SHA-256 (lines 83-85, 158). `FileUtils.java:498` also uses MD5. These are hashes, not public-key algorithms, so I left them out of the claims. MD5 and SHA-1 are weak and worth noting separately.

**Plan (nothing changed)**
1. Keep the certificate viewer as it is, because it only parses and displays certificates and does not choose any algorithm.
2. For DSA, either keep the display, since it only describes input certificates, or add a warning label. Add display branches for EC (P-384 or other curves) and for ML-DSA certificates, which the code currently shows as blank.
3. Show the RSA modulus size with a warning when it is not 3072 bits.
4. Separately, replace the MD5 and SHA-1 fingerprints with SHA-256 or stronger, if compatibility allows.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [104, 104], "algorithm": "RSA", "what": "key", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [117, 117], "algorithm": "DSA", "what": "key", "verdict": "flagged"}
]}
```