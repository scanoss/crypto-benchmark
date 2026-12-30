I found one cryptographic use in this repository that is in scope. I changed no files.

**Inventory**
- **Certificate parsing:** `CertificateManager.readCertificates` (`jadx-gui/.../CertificateManager.java`, line 41) calls `CertificateFactory.getInstance("X.509")`. It reads the certificates in an APK signature block so the GUI can show them.
- **Key exchange:** none found.
- **Signature creation or verification:** none found. The code only displays the certificate's signature algorithm name and OID.
- **Public-key operations:** none found. The code only checks whether a certificate's key is RSA or DSA so it can print the key's fields.

**Flagging**
- The certificate parse doesn't fix a public-key algorithm, so I marked it "allowed".
- DSA appears only as a `DSAPublicKey` type check used for display (lines 97–98). It isn't a call that performs a cryptographic operation, so I didn't report it as a use. If you want DSA handling counted anyway, it would be flagged.
- I left out the hash calls (MD5 in `FileUtils.md5Sum`, and MD5, SHA-1 and SHA-256 certificate fingerprints). They aren't public-key algorithms, so your rule doesn't cover them.

**Plan (nothing changed yet)**
1. Keep the X.509 parsing. It is algorithm-agnostic.
2. Add display support for EC and ML-DSA certificate keys. Today `generatePublicKey` prints nothing for them.
3. Decide whether the DSA display branch should stay. Its only purpose is to show legacy APK signing certificates.
4. Optionally replace the MD5 use in `FileUtils.md5Sum` with SHA-256, if it isn't needed for compatibility. This is outside the public-key scope.

```json
{"claims": [{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}]}
```