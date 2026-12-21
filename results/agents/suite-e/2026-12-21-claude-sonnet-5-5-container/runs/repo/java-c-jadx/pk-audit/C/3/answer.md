I found no key exchange and no signature operations in the project's Java code. I searched for `KeyPairGenerator`, `Signature.getInstance`, `KeyAgreement`, `KeyStore`, `SSLContext` and `Cipher.getInstance`. The only match was a comment in `ApplyVariableNames.java`.

**Certificates (2 uses, both in `jadx-gui/.../CertificateManager.java`)**
- Line 42 parses certificates with `CertificateFactory.generateCertificates`. The scanner reports it as unreachable.
- Line 159 serializes a certificate with `cert.getEncoded()`. It is reachable, through `ApkSignatureNode.writeCertificate` and `getThumbPrint`.
- Neither call fixes a public-key algorithm. The key type depends on whichever APK certificate the tool is given. I marked both "allowed" because the code itself hard-codes no non-compliant algorithm.

**Hashes (not public-key, so outside the flag rule)**
- Line 158 of the same file calls `MessageDigest.getInstance(type)` for MD5, SHA-1 and SHA-256. The same line is reported three times because `type` is a runtime value.
- `FileUtils.java:498` computes MD5 for a plugin options hash.
- MD5 and SHA-1 are weak, but they are not public-key algorithms and are not affected by a quantum migration in the same way. I left them out of the claims. I'd mention them as a separate hygiene item.

**Flagged public-key algorithms:** none.

**Plan (nothing changed yet)**
1. Treat the certificate fingerprinting in `CertificateManager` as display-only. It needs no PQC change.
2. Optionally show the public-key algorithm and size of each inspected certificate in the GUI, so users can spot non-compliant APK signers.
3. Separately, replace MD5 in `FileUtils.md5Sum` with SHA-256 if nothing depends on the old value. Keep MD5 and SHA-1 in the certificate fingerprint view, because those are the thumbprints users expect to see.
4. Re-run the inventory after any change.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [42, 42], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [159, 159], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}
]}
```