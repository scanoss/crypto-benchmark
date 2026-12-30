The repository (jadx) isn't ready for post-quantum cryptography, though its exposure is small. It has no key generation, signing, encryption or key exchange of its own. Three places touch public-key material that a quantum computer breaks, and all three are in jadx-gui:

- **Certificate parsing** (`CertificateManager.java:41-42`): `CertificateFactory.getInstance` with the X.509 type parses certificates found in APKs. Those certificates carry RSA, DSA or EC keys, so this is a use of quantum-vulnerable public-key material. The algorithm isn't fixed by the call, so I recorded it as "unknown".
- **Public-key inspection** (`CertificateManager.java:93`): `x509cert.getPublicKey()` is read, and the code then branches on RSA and DSA keys (lines 94-99). It displays the RSA modulus and exponent (lines 103-114) and the DSA parameters (line 116 onward). I recorded this once as RSA, but the same call also covers DSA.
- **APK signature verification** (`ApkSignatureNode.java:174-176`): `ApkVerifier.Builder(...).build()` and `verifier.verify()` check APK v1, v2, v3 and v3.1 signatures. These are RSA, DSA or ECDSA signatures, and the algorithm isn't fixed in the code, so I recorded it as "unknown".

The hash uses are not quantum-broken in the sense you asked about, so I left them out. They are MD5, SHA-1 and SHA-256 fingerprints in `CertificateManager.java:158` and an MD5 call in `FileUtils.java:498`.

I only searched with a grep for common crypto API names, so a use under an unusual name could be missing. I read the `CertificateManager.java` and `ApkSignatureNode.java` code around the matches, but I did not open `FileUtils.java`.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": "quantum-vulnerable"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [93, 93], "algorithm": "RSA", "what": "key", "verdict": "quantum-vulnerable"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [174, 176], "algorithm": "unknown", "what": "signature", "verdict": "quantum-vulnerable"}
]}
```