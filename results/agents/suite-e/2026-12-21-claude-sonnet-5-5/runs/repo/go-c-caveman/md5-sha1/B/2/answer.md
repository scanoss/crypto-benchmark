I found no MD5 or SHA-1 use in this repository. The inventory has 443 findings, all in the project's own code. Searching it for "md5" and for "sha1" (which also matches "SHA-1") returned nothing for either.

The hash algorithms it does list are SHA-256 (231 findings) and SHA-512 (4). It also lists HMAC-SHA-256, RSA, ECDSA, Ed25519, AES-GCM, TLS and CSPRNG findings. None of these is MD5 or SHA-1, so there is nothing to mark safe or unsafe.

The inventory only covers calls the scanner detected. If a Go file computes MD5 or SHA-1 in some way the scanner doesn't recognize, it would not appear here.

```json
{"claims": []}
```