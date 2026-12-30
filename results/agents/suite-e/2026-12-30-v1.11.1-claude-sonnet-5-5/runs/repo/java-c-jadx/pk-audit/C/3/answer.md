**Audit result:** I found no key exchange in this project and no public-key algorithm that the code fixes. The scanner reported 7 findings in 3 files. Four of them are hash calls, and I left those out because they aren't public-key algorithms. The other three involve signatures or certificates, and all three handle third-party APK material, so the algorithm depends on the input file.

I did not open the source files. This rests on the scanner's inventory alone.

**Signatures and certificates**
- **`ApkSignatureNode.java:176`:** `ApkVerifier.verify()` from apksig checks the signature of an APK that the user loads. The algorithm could be RSA, ECDSA or DSA, depending on that APK, so I marked it **flagged** because it can't be shown to be P-384 or RSA-3072.
- **`CertificateManager.java:42`:** `CertificateFactory.generateCertificates` parses certificates. The scanner marks this call unreachable. The key algorithm comes from the input, so I marked it **flagged**.
- **`CertificateManager.java:159`:** `cert.getEncoded()` serializes a certificate to DER for fingerprinting. The key algorithm comes from the input, so I marked it **flagged**.

**Hashes (not part of the flagging rule)**
- **`FileUtils.java:498`:** MD5, used for an input hash.
- **`CertificateManager.java:158`:** the digest type is a parameter. The scanner lists MD5, SHA-1 and SHA-256 for this call, and it is used for certificate fingerprints.

These hashes are weak, but they don't affect the post-quantum migration. I put them in the plan as a low-priority item and left them out of the claims.

**Plan (nothing has been changed)**
1. Read the three files to confirm the findings. Check whether `CertificateManager` and `ApkSignatureNode` can see the certificate's key type and signature algorithm.
2. Add a read-only log or report of the public-key algorithm and key size of each certificate and APK signature. That would show which are RSA below 3072 bits, ECDSA other than P-384, or DSA.
3. Decide a policy. APK signing is set by the Android ecosystem, so jadx can't move it to ML-DSA. The practical result is probably to document these uses as "verify only, input-dependent" and accept them.
4. Optionally replace the MD5 and SHA-1 fingerprints with SHA-256, or keep them as display-only values for compatibility.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [176, 176], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```