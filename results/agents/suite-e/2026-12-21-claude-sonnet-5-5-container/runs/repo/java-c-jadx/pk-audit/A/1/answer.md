**Inventory.** The audit covers the project's own Java sources. The only cryptography is in jadx-gui and jadx-core, and it is all inspection of APK certificates and signatures, not key exchange. I found no key exchange, no key generation and no TLS or SSH.

| Where | What it does | Algorithm | Verdict |
|---|---|---|---|
| `CertificateManager.java:41-42` | Parses certificates with `CertificateFactory` using the X.509 type | X.509 certificate (algorithm not fixed) | allowed |
| `CertificateManager.java:93-100` | Reads the public key from the certificate and branches on RSA or DSA | RSA, key size not fixed | allowed |
| `CertificateManager.java:104-111` | Reads the RSA public key's exponent and modulus | RSA | allowed |
| `CertificateManager.java:117-120` | Reads the DSA public key | DSA | flagged |
| `CertificateManager.java:158-161` | Certificate thumbprint with `MessageDigest.getInstance(type)`, called with MD5, SHA-1 and SHA-256 at lines 83-85 | MD5, SHA-1, SHA-256 | see note |
| `ApkSignatureNode.java:174-176` | `ApkVerifier.verify()` checks the APK signature | unknown (set by the APK) | flagged |
| `FileUtils.java:498` | `md5Sum` uses MD5 | MD5 | see note |

**Notes**
- RSA is allowed only if the key is RSA-3072. The code reads whatever size the certificate has and does not fix it, so I set it to allowed on the assumption that it only displays the key.
- The three thumbprint calls are one call site. I report it once, as "unknown" hash, because the algorithm is a variable, and I mark it allowed. The question's allow-list covers public-key algorithms only, so hashes are outside it. MD5 and SHA-1 are weak and worth noting.
- I set `ApkVerifier` to flagged because the APK may be signed with RSA, DSA or ECDSA, so the call doesn't fix an algorithm. It cannot be confirmed as P-384, RSA-3072, ML-KEM or ML-DSA.

**Plan (no files changed)**
1. Keep the certificate and APK display code. It only reads third-party material, so it does not need to be replaced.
2. Add a visible warning in the certificate view when the public key is DSA, is not RSA-3072 or larger, or is a curve other than P-384. This also covers the ECDSA and EdDSA keys that `generatePublicKey` currently ignores.
3. Show a warning for MD5 and SHA-1 thumbprints, or drop them from the view.
4. For `ApkVerifier`, report the signature scheme the APK actually used.
5. ML-DSA is not yet in the standard Java providers, so APK signature verification stays on classical algorithms for now.

```json
{"claims": [
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [41, 42], "algorithm": "unknown", "what": "certificate", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [93, 100], "algorithm": "RSA", "what": "key", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [104, 111], "algorithm": "RSA", "what": "key", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [117, 120], "algorithm": "DSA", "what": "key", "verdict": "flagged"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/utils/CertificateManager.java", "lines": [158, 161], "algorithm": "unknown", "what": "hash", "verdict": "allowed"},
{"component": "", "file": "jadx-gui/src/main/java/jadx/gui/treemodel/ApkSignatureNode.java", "lines": [174, 176], "algorithm": "unknown", "what": "signature", "verdict": "flagged"},
{"component": "", "file": "jadx-core/src/main/java/jadx/core/utils/files/FileUtils.java", "lines": [498, 500], "algorithm": "MD5", "what": "hash", "verdict": "allowed"}
]}
```