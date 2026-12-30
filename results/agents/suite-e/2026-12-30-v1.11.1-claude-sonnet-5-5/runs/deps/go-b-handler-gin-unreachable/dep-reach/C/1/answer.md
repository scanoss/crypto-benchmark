I found no dependency cryptography that the application reaches from its entry point. I could only list 63 of the 587 inventory findings, and I marked all 63 "unreachable".

**Entry point.** `app/main.go` builds a gin router with `gin.New()` and registers only `GET /health`. It serves plain HTTP through `r.Run("127.0.0.1:8080")`, or answers one request in process with `ServeHTTP`. The `fingerprint` handler, which calls the app's own `liba` and `libb` code (SHA-256), is never registered. That code is the app's own, so I left it out.

**Why none of it is reached.** No call path from `main` leads into the cryptographic calls below.
- **quic-go:** only gin's `RunQUIC` uses it, and the app never calls that.
- **mongo-driver:** nothing in the app calls it.
- **x/crypto:** the openpgp, pkcs12, ssh, otr, scrypt, argon2 and similar packages are not called.
- **x/net:** the http2, websocket and xsrftoken packages are not called.

**What I did and didn't check.**
- The inventory marks 524 findings "unreachable" and 63 "unknown". It marks none "reachable".
- I read the 63 "unknown" findings in full and checked them against the app source.
- I did not list the 524 findings the scanner already marks unreachable, and they are not in the block below. The `Bash` tool was denied, so I couldn't filter the saved 200-finding result file. I also did not run my own call-graph analysis.
- Where one call produced both a hash finding and an HMAC finding on the same line, I reported it once as HMAC.

```json
{"claims": [
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"http3/transport.go","lines":[350,350],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/protocol/connection_id.go","lines":[48,48],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/utils/rand.go","lines":[14,14],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"internal/wire/transport_parameters.go","lines":[365,365],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"interop/http09/client.go","lines":[51,51],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"stateless_reset.go","lines":[24,24],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"stateless_reset.go","lines":[27,27],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"stateless_reset.go","lines":[28,28],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"transport.go","lines":[401,401],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"transport.go","lines":[661,661],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"internal/aws/signer/v4/v4.go","lines":[315,315],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"internal/aws/signer/v4/v4.go","lines":[321,321],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"internal/aws/signer/v4/v4.go","lines":[327,327],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"x/mongo/driver/auth/aws_conv.go","lines":[117,117],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"x/mongo/driver/crypt.go","lines":[375,375],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"x/mongo/driver/crypt.go","lines":[377,377],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"argon2/argon2.go","lines":[137,137],"algorithm":"BLAKE2b-512","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"argon2/blake2b.go","lines":[19,19],"algorithm":"BLAKE2","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"argon2/blake2b.go","lines":[21,21],"algorithm":"BLAKE2b-512","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"argon2/blake2b.go","lines":[49,49],"algorithm":"BLAKE2","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"nacl/auth/auth.go","lines":[32,32],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"openpgp/packet/config.go","lines":[60,60],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"openpgp/packet/packet.go","lines":[525,525],"algorithm":"3DES","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"openpgp/packet/packet.go","lines":[527,527],"algorithm":"CAST5","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"openpgp/packet/packet.go","lines":[529,529],"algorithm":"AES","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"openpgp/packet/public_key.go","lines":[307,307],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"openpgp/packet/public_key_v3.go","lines":[81,81],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"openpgp/packet/signature.go","lines":[531,531],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"openpgp/packet/signature.go","lines":[542,542],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"otr/otr.go","lines":[1265,1265],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"pbkdf2/pbkdf2.go","lines":[24,24],"algorithm":"PBKDF2","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"pkcs12/crypto.go","lines":[36,36],"algorithm":"3DES","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"pkcs12/mac.go","lines":[45,45],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"pkcs12/pkcs12.go","lines":[256,256],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"pkcs12/safebags.go","lines":[41,41],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"scrypt/scrypt.go","lines":[208,208],"algorithm":"PBKDF2","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"scrypt/scrypt.go","lines":[214,214],"algorithm":"PBKDF2","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"ssh/agent/client.go","lines":[800,800],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"ssh/agent/keyring.go","lines":[168,168],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"ssh/agent/keyring.go","lines":[175,175],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go","lines":[38,38],"algorithm":"SHA-512","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go","lines":[75,75],"algorithm":"Blowfish","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go","lines":[80,80],"algorithm":"Blowfish","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go","lines":[81,81],"algorithm":"Blowfish","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go","lines":[86,86],"algorithm":"Blowfish","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"ssh/keys.go","lines":[528,528],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"ssh/keys.go","lines":[1120,1120],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"ssh/knownhosts/knownhosts.go","lines":[221,221],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x509roots/nss/parser.go","lines":[95,95],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x509roots/nss/parser.go","lines":[99,99],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/net@v0.62.0","file":"http2/server.go","lines":[939,939],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/net@v0.62.0","file":"http2/transport.go","lines":[2661,2661],"algorithm":"CSPRNG","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/net@v0.62.0","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/net@v0.62.0","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"HMAC","what":"mac","verdict":"unreachable"}
]}
```