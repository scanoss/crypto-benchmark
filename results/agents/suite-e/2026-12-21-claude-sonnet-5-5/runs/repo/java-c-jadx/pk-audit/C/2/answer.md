I found no key exchange or standalone signature calls in the project's own Java code. The only public-key material is X.509 certificates that jadx reads from APK signatures, in `CertificateManager.java`. I made no changes.

**Inventory**
- **Key exchange:** none.
- **Signatures:** none are created or verified. `generateSignature` (line 73) only displays the certificate's signature algorithm name through `getSigAlgName()`.
- **Certificates:**
  - Lines 41–42 parse certificates with `CertificateFactory`. The scanner marks this unreachable.
  - Line 159 serializes a certificate with `getEncoded()`. It is reachable and only feeds the fingerprint hash.
- **Public-key types handled:** the code casts the certificate key to `RSAPublicKey` (line 104) or `DSAPublicKey` (line 117). I only saw these casts in a grep and did not read the surrounding code. The code does not fix the key size or curve, so I can't tie either path to RSA-3072.
- **Hashes:** MD5, SHA-1 and SHA-256 fingerprints (`FileUtils.java:498`, `CertificateManager.java:158`). These are not public-key algorithms, so I left them out of the claims. MD5 and SHA-1 are weak, but that is a separate issue from the post-quantum migration.

**Verdicts**
- **Certificate parsing (41–42):** flagged. It accepts whatever the APK carries, including DSA and RSA below 3072 bits, and no call fixes an algorithm.
- **Certificate serialization (159):** flagged. It handles the same unconstrained certificates, but it is only DER encoding for the fingerprint.

**Plan (for later, nothing done yet)**
1. Confirm that the certificates come only from analyzed APKs and not from jadx's own trust or TLS setup.
2. Keep the certificate display as is. jadx has to read legacy RSA and DSA signatures from the APKs it analyzes, so this is an analysis feature and not a place to migrate algorithms.
3. Add a warning in the GUI for DSA and RSA keys under 3072 bits, for non-P-384 EC curves, and for MD5 and SHA-1 fingerprints.
4. Make SHA-256 the default fingerprint, and keep MD5 and SHA-1 only for compatibility.
5. Re-run the inventory after any change.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": "flagged"}
]}
```