I found one use in scope, a certificate parse. It doesn't name a public-key algorithm, so I marked it "allowed". I changed nothing.

**Inventory**
- **Key exchange:** none found.
- **Signatures:** none found. The project has no `Signature.getInstance` call, key generation, or TLS/SSH context.
- **Certificates:** `CertificateManager.readCertificates` (jadx-gui, line 41) calls `CertificateFactory.getInstance("X.509")` and `generateCertificates(in)`. It only parses the APK signing certificates that the GUI shows. The key algorithm comes from whatever certificate is loaded, so it is "unknown". I'm calling it "allowed" because nothing in the code fixes a flagged algorithm. The certificates being inspected may well use RSA-2048 or similar.

**Out of scope but noted:** these are hashes, not public-key algorithms.
- `CertificateManager.getThumbPrint` (line 158) hashes with MD5, SHA-1 and SHA-256, called from lines 83–85.
- `FileUtils.md5Sum` (line 498) computes MD5.

I left them out of the claims. MD5 and SHA-1 are weak if anyone relies on them for integrity.

**Plan (nothing changed yet)**
1. No algorithm in the project's own code needs migrating. No keys are generated, nothing is signed, and there is no key exchange.
2. Optionally, show the public-key algorithm and size next to each certificate in the GUI. That would make non-PQ certificates visible to users.
3. Review the MD5 and SHA-1 thumbprints. Keep them only as display fingerprints, and prefer SHA-256.

```json
{"claims": [{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"}]}
```