The only cryptography the application reaches from its entry point is one SHA-256 call in the local `libb` module. I did not list the other 524 findings the scanner marked unreachable, so the unreachable list below is incomplete.

I read the application source to check reachability. The scanner marked nothing "reachable": 524 findings are "unreachable" and 63 are "unknown".

**Reachable**
- `main` registers `/health` and `/fingerprint`, and starts gin with `r.Run` or `ServeHTTP`.
- The `/fingerprint` handler calls `liba.Fingerprint`, which calls `libb.Digest`.
- `libb.Digest` calls `sha256.Sum256` (`libb/libb.go` line 6).
- The scanner did not report this call, because `libb` is a local module and not an installed third-party package. I found it by reading the source.

**Unreachable**
- I set the 63 "unknown" findings to unreachable. The application never calls `RunQUIC`, `RunTLS`, mongo-driver, or the `x/crypto` packages (ssh, openpgp, pkcs12, otr, argon2, scrypt). So the quic-go, mongo-driver and `x/crypto` findings are never called.
- The `x/net` findings are also never called. `x/net/http2`, `websocket` and `xsrftoken` are not used, because plain `r.Run` uses the standard library's HTTP server.
- This verdict for the 63 is my reading of the application source. The scanner did not confirm it.
- The other 524 findings, mostly `x/crypto` and quic-go, are marked unreachable by the scanner. I did not list them individually. I didn't check them against the source, so their verdicts rest on the scanner alone.

```json
{"claims": [
{"component":"libb","file":"libb/libb.go","lines":[6,6],"algorithm":"SHA-256","what":"hash","verdict":"reachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/http3/transport.go","lines":[350,350],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/internal/protocol/connection_id.go","lines":[48,48],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/internal/utils/rand.go","lines":[14,14],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/internal/wire/transport_parameters.go","lines":[365,365],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/interop/http09/client.go","lines":[51,51],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/stateless_reset.go","lines":[24,24],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/stateless_reset.go","lines":[27,27],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/stateless_reset.go","lines":[28,28],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/transport.go","lines":[401,401],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/github.com/quic-go/quic-go@v0.65.0","file":"quic-go/quic-go@v0.65.0/transport.go","lines":[661,661],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"mongo-driver/v2@v2.5.0/internal/aws/signer/v4/v4.go","lines":[315,315],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"mongo-driver/v2@v2.5.0/internal/aws/signer/v4/v4.go","lines":[321,321],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"mongo-driver/v2@v2.5.0/internal/aws/signer/v4/v4.go","lines":[327,327],"algorithm":"SHA-256","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"mongo-driver/v2@v2.5.0/x/mongo/driver/auth/aws_conv.go","lines":[117,117],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0","file":"mongo-driver/v2@v2.5.0/x/mongo/driver/crypt.go","lines":[375,377],"algorithm":"TLS","what":"protocol","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/argon2/argon2.go","lines":[137,137],"algorithm":"unknown","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/argon2/blake2b.go","lines":[19,21],"algorithm":"unknown","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/argon2/blake2b.go","lines":[49,49],"algorithm":"unknown","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/nacl/auth/auth.go","lines":[32,32],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/openpgp/packet/packet.go","lines":[525,525],"algorithm":"3DES","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/openpgp/packet/packet.go","lines":[527,527],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/openpgp/packet/packet.go","lines":[529,529],"algorithm":"AES","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/openpgp/packet/public_key.go","lines":[307,307],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/openpgp/packet/public_key_v3.go","lines":[81,81],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/openpgp/packet/signature.go","lines":[531,531],"algorithm":"DSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/openpgp/packet/signature.go","lines":[542,542],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/otr/otr.go","lines":[1265,1265],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/pbkdf2/pbkdf2.go","lines":[24,24],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/pkcs12/crypto.go","lines":[36,36],"algorithm":"3DES","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/pkcs12/mac.go","lines":[45,45],"algorithm":"HMAC","what":"mac","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/pkcs12/pkcs12.go","lines":[256,256],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/pkcs12/safebags.go","lines":[41,41],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/scrypt/scrypt.go","lines":[208,208],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/scrypt/scrypt.go","lines":[214,214],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/ssh/agent/client.go","lines":[800,800],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/ssh/agent/keyring.go","lines":[168,168],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/ssh/agent/keyring.go","lines":[175,175],"algorithm":"unknown","what":"signature","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go","lines":[38,38],"algorithm":"SHA-512","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go","lines":[75,75],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go","lines":[80,81],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go","lines":[86,86],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/ssh/keys.go","lines":[528,528],"algorithm":"RSA","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/ssh/keys.go","lines":[1120,1120],"algorithm":"Ed25519","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/ssh/knownhosts/knownhosts.go","lines":[221,221],"algorithm":"unknown","what":"key","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/x509roots/nss/parser.go","lines":[95,95],"algorithm":"unknown","what":"certificate","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/crypto@v0.58.0","file":"x/crypto@v0.58.0/x509roots/nss/parser.go","lines":[99,99],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/net@v0.62.0","file":"x/net@v0.62.0/http2/server.go","lines":[939,939],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/net@v0.62.0","file":"x/net@v0.62.0/http2/transport.go","lines":[2661,2661],"algorithm":"unknown","what":"other","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/net@v0.62.0","file":"x/net@v0.62.0/websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"pkg:golang/golang.org/x/net@v0.62.0","file":"x/net@v0.62.0/xsrftoken/xsrf.go","lines":[47,47],"algorithm":"HMAC","what":"mac","verdict":"unreachable"}
]}
```