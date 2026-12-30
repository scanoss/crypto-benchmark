The inventory gives no call path from the entry point to any dependency crypto. Its summary lists 587 findings, all in dependencies. 524 are marked unreachable and 63 are marked unknown. None is marked reachable. I could only read the 63 unknown findings. A shell tool wasn't available, so I didn't page through the 524 unreachable ones, and they aren't in the claims below.

The scanner gives no verdict for the 63 unknown findings, so I left their verdicts empty. I dropped the ones that aren't calls: the `crypto.SHA256` constant in `openpgp/packet/config.go`, the `rsa.PublicKey` type in `ssh/keys.go`, the `ed25519.PublicKey` conversion, and `tls.VersionTLS12`. I folded each hash passed to `hmac.New` into one HMAC claim.

The unknown findings are in quic-go, mongo-driver, x/crypto and x/net. They are mainly:
- **Randomness:** `crypto/rand` reads.
- **HMAC and SHA hashes:** in quic-go stateless reset, the mongo AWS signer, and x/net xsrftoken and websocket.
- **x/crypto:**
  - **Hashes and KDFs:** argon2/BLAKE2b, PBKDF2, scrypt.
  - **OpenPGP:** DSA and ECDSA signing, 3DES, CAST5 and AES ciphers, MD5 and SHA-1 fingerprints.
  - **PKCS#12:** parsing and its 3DES and HMAC-SHA1 use.
  - **SSH:** Blowfish in bcrypt_pbkdf, signers and public-key parsing.
- **TLS:** configs and dials in http3 and the mongo driver.

```json
{"claims": [
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"http3/transport.go","lines":[350,350],"algorithm":"TLS","what":"protocol","verdict":""},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/protocol/connection_id.go","lines":[48,48],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/utils/rand.go","lines":[14,14],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/wire/transport_parameters.go","lines":[365,365],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"interop/http09/client.go","lines":[51,51],"algorithm":"TLS","what":"protocol","verdict":""},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"stateless_reset.go","lines":[24,24],"algorithm":"HMAC","what":"mac","verdict":""},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"stateless_reset.go","lines":[27,27],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"stateless_reset.go","lines":[28,28],"algorithm":"HMAC","what":"mac","verdict":""},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"transport.go","lines":[401,401],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"transport.go","lines":[661,661],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"internal/aws/signer/v4/v4.go","lines":[315,315],"algorithm":"HMAC","what":"mac","verdict":""},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"internal/aws/signer/v4/v4.go","lines":[321,321],"algorithm":"SHA-256","what":"hash","verdict":""},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"internal/aws/signer/v4/v4.go","lines":[327,327],"algorithm":"SHA-256","what":"hash","verdict":""},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"x/mongo/driver/auth/aws_conv.go","lines":[117,117],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"x/mongo/driver/crypt.go","lines":[375,375],"algorithm":"TLS","what":"protocol","verdict":""},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"x/mongo/driver/crypt.go","lines":[377,377],"algorithm":"TLS","what":"protocol","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"argon2/argon2.go","lines":[137,137],"algorithm":"BLAKE2b","what":"hash","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"argon2/blake2b.go","lines":[19,19],"algorithm":"BLAKE2b","what":"hash","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"argon2/blake2b.go","lines":[21,21],"algorithm":"BLAKE2b","what":"hash","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"argon2/blake2b.go","lines":[49,49],"algorithm":"BLAKE2b","what":"hash","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"nacl/auth/auth.go","lines":[32,32],"algorithm":"HMAC","what":"mac","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"openpgp/packet/packet.go","lines":[525,525],"algorithm":"3DES","what":"key","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"openpgp/packet/packet.go","lines":[527,527],"algorithm":"CAST5","what":"key","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"openpgp/packet/packet.go","lines":[529,529],"algorithm":"AES","what":"key","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"openpgp/packet/public_key.go","lines":[307,307],"algorithm":"SHA-1","what":"hash","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"openpgp/packet/public_key_v3.go","lines":[81,81],"algorithm":"MD5","what":"hash","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"openpgp/packet/signature.go","lines":[531,531],"algorithm":"DSA","what":"signature","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"openpgp/packet/signature.go","lines":[542,542],"algorithm":"ECDSA","what":"signature","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"otr/otr.go","lines":[1265,1265],"algorithm":"unknown","what":"key","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"pbkdf2/pbkdf2.go","lines":[24,24],"algorithm":"PBKDF2","what":"other","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"pkcs12/crypto.go","lines":[36,36],"algorithm":"3DES","what":"key","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"pkcs12/mac.go","lines":[45,45],"algorithm":"HMAC","what":"mac","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"pkcs12/pkcs12.go","lines":[256,256],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"pkcs12/safebags.go","lines":[41,41],"algorithm":"unknown","what":"key","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"scrypt/scrypt.go","lines":[208,208],"algorithm":"PBKDF2","what":"other","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"scrypt/scrypt.go","lines":[214,214],"algorithm":"PBKDF2","what":"other","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"ssh/agent/client.go","lines":[800,800],"algorithm":"unknown","what":"signature","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"ssh/agent/keyring.go","lines":[168,168],"algorithm":"unknown","what":"signature","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"ssh/agent/keyring.go","lines":[175,175],"algorithm":"unknown","what":"signature","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go","lines":[38,38],"algorithm":"SHA-512","what":"hash","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go","lines":[75,75],"algorithm":"Blowfish","what":"key","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go","lines":[80,80],"algorithm":"Blowfish","what":"key","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go","lines":[81,81],"algorithm":"Blowfish","what":"key","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go","lines":[86,86],"algorithm":"Blowfish","what":"other","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"ssh/knownhosts/knownhosts.go","lines":[221,221],"algorithm":"unknown","what":"key","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x509roots/nss/parser.go","lines":[95,95],"algorithm":"unknown","what":"certificate","verdict":""},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x509roots/nss/parser.go","lines":[99,99],"algorithm":"SHA-1","what":"hash","verdict":""},
{"component":"pkg:golang/golang.org/x/net@v0.62.0","file":"http2/server.go","lines":[939,939],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:golang/golang.org/x/net@v0.62.0","file":"http2/transport.go","lines":[2661,2661],"algorithm":"unknown","what":"other","verdict":""},
{"component":"pkg:golang/golang.org/x/net@v0.62.0","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":""},
{"component":"pkg:golang/golang.org/x/net@v0.62.0","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"HMAC","what":"mac","verdict":""}
]}
```