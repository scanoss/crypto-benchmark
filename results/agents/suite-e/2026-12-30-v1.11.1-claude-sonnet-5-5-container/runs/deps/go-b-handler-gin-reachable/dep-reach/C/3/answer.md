Only one cryptographic use is reachable from the entry point. It is SHA-256 in `libb`, a local module that `go.mod` lists as an indirect dependency. The rest of the third-party crypto is never called.

**How the entry point reaches crypto.** `app/main.go` registers two gin routes. `/fingerprint` calls `liba.Fingerprint`, which calls `libb.Digest`, which calls `sha256.Sum256`. That hash is the only crypto on any path from `main`. `libb` is a local module (`replace ... => ../libb`), so you could count it as the project's own code and leave it out. I included it because `go.mod` lists it as a dependency. The scanner did not report it.

**The scanner's findings.** It reported 587 findings in third-party dependencies. It marked 524 of them unreachable and left 63 as unknown, so it marked none reachable. The 587 are in gin's transitive dependencies: `quic-go`, `mongo-driver`, `x/crypto`, `x/net`, `validator` and `protobuf`. `app` only uses `gin.New`, `GET`, `Run` and `ServeHTTP`. Nothing on those paths calls into those packages' crypto. Gin's default path uses `net/http` and does not touch the `quic-go` HTTP/3 code or the `x/net` HTTP/2 code. The validator's hashes only run on request binding, which `app` never uses.

**What I did not check.** The Go module cache is not on this machine, so I could not read the dependency source. My "unreachable" verdicts for the 63 unknown findings rest on `app`'s imports and call sites. They do not rest on a call graph.

**What the claims list covers.**
- It lists the 63 unknown findings, each marked unreachable. I left out entries that were duplicates, constants, types or config values rather than calls. Examples are the SHA-256 on the same line as an `hmac.New`, `crypto.SHA256` as a return value, and `var key rsa.PublicKey`. I also left out the two `tls.Config` findings in `quic-go` (`http3/transport.go:350`, `interop/http09/client.go:51`) and the `tls.Config` on `crypt.go:375` (the `tls.Dial` on line 377 is listed).
- I did not list the other 524 unreachable findings one by one. They include the `x/crypto` ssh, nacl, curve25519, chacha and sha3 code, the rest of `quic-go`, and the `validator` and `protobuf` hashes. They are all unreachable on the same reasoning.

```json
{"claims": [
{"component": "example.com/cbench/handler-gin/libb", "file": "libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:golang/github.com/quic-go/quic-go@v0.65.0", "file": "internal/protocol/connection_id.go", "lines": [48, 48], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/quic-go/quic-go@v0.65.0", "file": "internal/utils/rand.go", "lines": [14, 14], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/quic-go/quic-go@v0.65.0", "file": "internal/wire/transport_parameters.go", "lines": [365, 365], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/quic-go/quic-go@v0.65.0", "file": "stateless_reset.go", "lines": [24, 24], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/quic-go/quic-go@v0.65.0", "file": "stateless_reset.go", "lines": [27, 27], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/quic-go/quic-go@v0.65.0", "file": "stateless_reset.go", "lines": [28, 28], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/quic-go/quic-go@v0.65.0", "file": "transport.go", "lines": [401, 401], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/quic-go/quic-go@v0.65.0", "file": "transport.go", "lines": [661, 661], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0", "file": "internal/aws/signer/v4/v4.go", "lines": [315, 315], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0", "file": "internal/aws/signer/v4/v4.go", "lines": [321, 321], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0", "file": "internal/aws/signer/v4/v4.go", "lines": [327, 327], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0", "file": "x/mongo/driver/auth/aws_conv.go", "lines": [117, 117], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0", "file": "x/mongo/driver/crypt.go", "lines": [377, 377], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "argon2/argon2.go", "lines": [137, 137], "algorithm": "BLAKE2b", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "argon2/blake2b.go", "lines": [19, 19], "algorithm": "BLAKE2b", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "argon2/blake2b.go", "lines": [21, 21], "algorithm": "BLAKE2b", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "argon2/blake2b.go", "lines": [49, 49], "algorithm": "BLAKE2b", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "nacl/auth/auth.go", "lines": [32, 32], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "openpgp/packet/packet.go", "lines": [525, 525], "algorithm": "3DES", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "openpgp/packet/packet.go", "lines": [527, 527], "algorithm": "CAST5", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "openpgp/packet/packet.go", "lines": [529, 529], "algorithm": "AES", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "openpgp/packet/public_key.go", "lines": [307, 307], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "openpgp/packet/public_key_v3.go", "lines": [81, 81], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "openpgp/packet/signature.go", "lines": [531, 531], "algorithm": "DSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "openpgp/packet/signature.go", "lines": [542, 542], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "otr/otr.go", "lines": [1265, 1265], "algorithm": "unknown", "what": "key", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "pbkdf2/pbkdf2.go", "lines": [24, 24], "algorithm": "PBKDF2", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "pkcs12/crypto.go", "lines": [36, 36], "algorithm": "3DES", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "pkcs12/mac.go", "lines": [45, 45], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "pkcs12/pkcs12.go", "lines": [256, 256], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "pkcs12/safebags.go", "lines": [41, 41], "algorithm": "unknown", "what": "key", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "scrypt/scrypt.go", "lines": [208, 208], "algorithm": "PBKDF2", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "scrypt/scrypt.go", "lines": [214, 214], "algorithm": "PBKDF2", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "ssh/agent/client.go", "lines": [800, 800], "algorithm": "unknown", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "ssh/agent/keyring.go", "lines": [168, 168], "algorithm": "unknown", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "ssh/agent/keyring.go", "lines": [175, 175], "algorithm": "unknown", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go", "lines": [38, 38], "algorithm": "SHA-512", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go", "lines": [75, 75], "algorithm": "Blowfish", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go", "lines": [80, 80], "algorithm": "Blowfish", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go", "lines": [81, 81], "algorithm": "Blowfish", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go", "lines": [86, 86], "algorithm": "Blowfish", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "ssh/knownhosts/knownhosts.go", "lines": [221, 221], "algorithm": "unknown", "what": "key", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "x509roots/nss/parser.go", "lines": [95, 95], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "x509roots/nss/parser.go", "lines": [99, 99], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/net@v0.62.0", "file": "http2/server.go", "lines": [939, 939], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/net@v0.62.0", "file": "http2/transport.go", "lines": [2661, 2661], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/net@v0.62.0", "file": "websocket/hybi.go", "lines": [391, 391], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/net@v0.62.0", "file": "xsrftoken/xsrf.go", "lines": [47, 47], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```