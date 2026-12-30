The scanner found no cryptography in the dependencies that the application reaches from its entry point. Of the 587 findings, 524 are marked unreachable and 63 are "unknown", meaning the scanner could not decide. None are marked reachable.

**What I covered.** I read the full list of 63 "unknown" findings. For the unreachable findings I pulled only the public-key primitives, which are the ones that matter for a post-quantum migration:
- 42 signatures
- 17 key agreements
- 7 RSA and ElGamal encryption or key-generation uses
- 6 ML-KEM uses

I did not list the remaining unreachable hash, MAC, block-cipher, random-number and protocol findings. The claims below also leave out the "related-crypto-material" findings. They repeat lines already claimed, such as shared secrets from ECDH, X25519 and ML-KEM.

**Findings.**
- **Unreachable, public-key:** The claims below are all in `golang.org/x/crypto`, plus Ed25519 key generation in `quic-go` example and test-tool code.
  - ACME and autocert: ECDSA P-256 and RSA key generation.
  - `ed25519` and `nacl/sign`: Ed25519 key generation, signing and verification.
  - OpenPGP: RSA, DSA and ECDSA signature checks, DSA and ECDSA signing, RSA key generation, and RSA and ElGamal encryption and decryption.
  - `otr`: DSA signing, verification, parameter generation and key generation.
  - `ssh`: RSA, DSA, ECDSA and Ed25519 signature checks.
  - `curve25519` and `nacl/box`: ECDH and X25519.
  - SSH key exchange: X25519, and ML-KEM-768 in `ssh/mlkem.go`.
  - ML-KEM is the only post-quantum-safe primitive here, and it is unreachable too.
- **Unknown, not claimed:** These include TLS configuration and dial in `quic-go` and the mongo driver, HMAC-SHA-256 in `quic-go` and the mongo AWS signer, and random-number calls. They also include `x/crypto` items (PBKDF2/scrypt, BLAKE2b in Argon2, OpenPGP DSA/ECDSA signing, PKCS#12, SSH signer helpers) and `x/net` items (HTTP/2 random pings, WebSocket SHA-1, XSRF HMAC-SHA-1). Because no call path is shown for them, I did not give them a "reachable" verdict. I left them out because the verdict can only be "reachable" or "unreachable".

```json
{"claims": [
{"component":"github.com/quic-go/quic-go","file":"example/echo/echo.go","lines":[96,96],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"integrationtests/tools/crypto.go","lines":[34,34],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"integrationtests/tools/crypto.go","lines":[59,59],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/quic-go/quic-go","file":"integrationtests/tools/crypto.go","lines":[91,91],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/acme.go","lines":[787,787],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[636,636],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[638,638],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/autocert.go","lines":[940,940],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/internal/acmetest/ca.go","lines":[94,94],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/internal/acmetest/ca.go","lines":[556,556],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/autocert/internal/acmetest/ca.go","lines":[562,562],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/internal/acmeprobe/prober.go","lines":[107,107],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"acme/internal/acmeprobe/prober.go","lines":[424,424],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[51,51],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[59,59],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[65,65],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ed25519/ed25519.go","lines":[71,71],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[31,31],"algorithm":"Ed25519","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[44,44],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/sign/sign.go","lines":[61,61],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"openpgp/packet/public_key.go","lines":[523,523],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"openpgp/packet/public_key.go","lines":[535,535],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"openpgp/packet/public_key.go","lines":[541,541],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"openpgp/packet/public_key.go","lines":[574,574],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"openpgp/packet/public_key.go","lines":[585,585],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"openpgp/packet/public_key_v3.go","lines":[211,211],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[685,685],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[762,762],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1232,1232],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1242,1242],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1275,1275],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"otr/otr.go","lines":[1278,1278],"algorithm":"DSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/agent/client.go","lines":[280,280],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/agent/server.go","lines":[298,298],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/agent/server.go","lines":[408,408],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[604,604],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[719,719],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[757,757],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[835,835],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[843,843],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[931,931],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1078,1078],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1189,1189],"algorithm":"Ed25519","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/keys.go","lines":[1751,1751],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[40,40],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[44,44],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[79,79],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[83,83],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"curve25519/curve25519.go","lines":[87,87],"algorithm":"ECDH","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[71,71],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"nacl/box/box.go","lines":[82,82],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[474,474],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[507,507],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/kex.go","lines":[551,551],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mlkem.go","lines":[65,65],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mlkem.go","lines":[122,122],"algorithm":"X25519","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"openpgp/keys.go","lines":[518,518],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"openpgp/keys.go","lines":[522,522],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"openpgp/packet/encrypted_key.go","lines":[88,88],"algorithm":"ElGamal","what":"public-key-encryption","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"openpgp/packet/encrypted_key.go","lines":[167,167],"algorithm":"RSA","what":"public-key-encryption","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"openpgp/packet/encrypted_key.go","lines":[186,186],"algorithm":"ElGamal","what":"public-key-encryption","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mlkem.go","lines":[34,34],"algorithm":"ML-KEM","what":"key-generation","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mlkem.go","lines":[59,59],"algorithm":"ML-KEM","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mlkem.go","lines":[109,109],"algorithm":"ML-KEM","what":"key-exchange","verdict":"unreachable"},
{"component":"golang.org/x/crypto","file":"ssh/mlkem.go","lines":[114,114],"algorithm":"ML-KEM","what":"key-exchange","verdict":"unreachable"}
]}
```