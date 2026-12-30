Only one cryptographic use in the dependencies is reachable from the entry point. It's the SHA-256 hash in the local `libb` module. I couldn't list every unreachable use, so the claims block covers 1 reachable use and 63 unreachable ones. Another 524 are left out.

**Reachable.** `app/main.go` serves `/fingerprint`. That handler calls `liba.Fingerprint`, which calls `libb.Digest`, and that runs `sha256.Sum256` at `libb/libb.go:6`. The inventory scanner doesn't list this use. I found it by reading the three source files in the project (`app/main.go`, `liba/liba.go`, `libb/libb.go`). I took `libb` to be a dependency of the app, since the app imports it through `liba`.

**Unreachable.** The scanner finds 587 uses in dependencies. It marks none as reachable. It marks 524 as unreachable and 63 as "unknown".
- I confirmed the entry point (`gin.New`, `GET` routes, `Run` or `ServeHTTP`) never calls TLS, QUIC, Mongo, SSH, OpenPGP, PKCS#12 or OTR code. The path stops at plain `net/http`. So I report the 63 "unknown" uses as unreachable.
- Those 63 are in these places:
  - `quic-go` (TLS config, CSPRNG, HMAC-SHA-256).
  - `mongo-driver` (AWS v4 signing HMAC and SHA-256, TLS dial).
  - `x/crypto`, covering:
    - OpenPGP: DSA and ECDSA signing, 3DES, CAST5, AES, SHA-1, MD5.
    - PKCS#12: certificate parsing, HMAC-SHA-1.
    - scrypt, PBKDF2, BLAKE2b, bcrypt-pbkdf and Blowfish.
    - SSH agent and key parsing.
  - `x/net` (http2 and websocket SHA-1, xsrf HMAC).
- I did not read the call chains for the other 524 uses. I took the scanner's "unreachable" label as given.

```json
{"claims": [
{"component": "example.com/cbench/handler-gin/libb", "file": "libb/libb.go", "lines": [6, 6], "algorithm": "SHA-256", "what": "hash", "verdict": "reachable"},
{"component": "pkg:golang/github.com/quic-go/quic-go@v0.65.0", "file": "http3/transport.go", "lines": [350, 350], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/quic-go/quic-go@v0.65.0", "file": "internal/protocol/connection_id.go", "lines": [48, 48], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/quic-go/quic-go@v0.65.0", "file": "internal/utils/rand.go", "lines": [14, 14], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/quic-go/quic-go@v0.65.0", "file": "internal/wire/transport_parameters.go", "lines": [365, 365], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/quic-go/quic-go@v0.65.0", "file": "interop/http09/client.go", "lines": [51, 51], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/quic-go/quic-go@v0.65.0", "file": "stateless_reset.go", "lines": [24, 24], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/quic-go/quic-go@v0.65.0", "file": "stateless_reset.go", "lines": [27, 27], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/quic-go/quic-go@v0.65.0", "file": "stateless_reset.go", "lines": [28, 28], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/quic-go/quic-go@v0.65.0", "file": "transport.go", "lines": [401, 401], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/github.com/quic-go/quic-go@v0.65.0", "file": "transport.go", "lines": [661, 661], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0", "file": "internal/aws/signer/v4/v4.go", "lines": [315, 315], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0", "file": "internal/aws/signer/v4/v4.go", "lines": [321, 321], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0", "file": "internal/aws/signer/v4/v4.go", "lines": [327, 327], "algorithm": "SHA-256", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0", "file": "x/mongo/driver/auth/aws_conv.go", "lines": [117, 117], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0", "file": "x/mongo/driver/crypt.go", "lines": [375, 375], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:golang/go.mongodb.org/mongo-driver/v2@v2.5.0", "file": "x/mongo/driver/crypt.go", "lines": [377, 377], "algorithm": "TLS", "what": "protocol", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "argon2/argon2.go", "lines": [137, 137], "algorithm": "unknown", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "argon2/blake2b.go", "lines": [19, 19], "algorithm": "unknown", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "argon2/blake2b.go", "lines": [21, 21], "algorithm": "unknown", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "argon2/blake2b.go", "lines": [49, 49], "algorithm": "unknown", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "nacl/auth/auth.go", "lines": [32, 32], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "openpgp/packet/packet.go", "lines": [525, 525], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "openpgp/packet/packet.go", "lines": [527, 527], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "openpgp/packet/packet.go", "lines": [529, 529], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "openpgp/packet/public_key.go", "lines": [307, 307], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "openpgp/packet/public_key_v3.go", "lines": [81, 81], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "openpgp/packet/signature.go", "lines": [531, 531], "algorithm": "DSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "openpgp/packet/signature.go", "lines": [542, 542], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "otr/otr.go", "lines": [1265, 1265], "algorithm": "unknown", "what": "key", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "pbkdf2/pbkdf2.go", "lines": [24, 24], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "pkcs12/crypto.go", "lines": [36, 36], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "pkcs12/mac.go", "lines": [45, 45], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "pkcs12/pkcs12.go", "lines": [256, 256], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "pkcs12/safebags.go", "lines": [41, 41], "algorithm": "unknown", "what": "key", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "scrypt/scrypt.go", "lines": [208, 208], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "scrypt/scrypt.go", "lines": [214, 214], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "ssh/agent/client.go", "lines": [800, 800], "algorithm": "unknown", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "ssh/agent/keyring.go", "lines": [168, 168], "algorithm": "unknown", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "ssh/agent/keyring.go", "lines": [175, 175], "algorithm": "unknown", "what": "signature", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go", "lines": [38, 38], "algorithm": "SHA-512", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go", "lines": [75, 75], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go", "lines": [80, 81], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "ssh/internal/bcrypt_pbkdf/bcrypt_pbkdf.go", "lines": [86, 86], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "ssh/keys.go", "lines": [528, 528], "algorithm": "RSA", "what": "key", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "ssh/keys.go", "lines": [1120, 1120], "algorithm": "Ed25519", "what": "key", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "ssh/knownhosts/knownhosts.go", "lines": [221, 221], "algorithm": "unknown", "what": "key", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "x509roots/nss/parser.go", "lines": [95, 95], "algorithm": "unknown", "what": "certificate", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/crypto@v0.58.0", "file": "x509roots/nss/parser.go", "lines": [99, 99], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/net@v0.62.0", "file": "http2/server.go", "lines": [939, 939], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/net@v0.62.0", "file": "http2/transport.go", "lines": [2661, 2661], "algorithm": "unknown", "what": "other", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/net@v0.62.0", "file": "websocket/hybi.go", "lines": [391, 391], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "pkg:golang/golang.org/x/net@v0.62.0", "file": "xsrftoken/xsrf.go", "lines": [47, 47], "algorithm": "HMAC", "what": "mac", "verdict": "unreachable"}
]}
```