Nine uses of the listed algorithms are reachable from `app/cmd/opencodereview`, and eight are not. I found no DSA, Ed25519, X25519 or ECDH use in any dependency. This is a manual read of imports and call sites, because there is no Go toolchain here to build a call graph.

**Reachable**
- **AWS login DPoP signing** (`aws-sdk-go-v2/credentials@v1.19.34/logincreds/dpop.go`):
  - `ecdsa.Sign` on line 65 and `x509.ParseECPrivateKey` on line 83 are ECDSA on P-256.
  - The app calls `awsconfig.LoadDefaultConfig` in `internal/llm/client.go`. That reaches `logincreds`, whose `mkdpop` calls both.
- **AWS SSO token cache path** (`credentials@v1.19.34/ssocreds/sso_cached_token.go:32`): `sha1.New()` hashes the cache key. `config/resolve_credentials.go:239` calls it.
- **AWS SigV4a signing** (`internal/v4a@v1.4.36/v4a.go`):
  - Line 60 creates the P-256 curve.
  - Lines 146–150 derive the ECDSA private key.
  - Line 485 signs with ECDSA.
  - `service/sts` registers the SigV4a signer, and `config` imports `sts`.
- **tiktoken cache key** (`pkoukk/tiktoken-go@v0.1.8/load.go:53`): `sha1.Sum` is reachable only through the default BPE loader. The app replaces that loader in an `init()` in `internal/llm/embedded_loader.go`, so at run time this line probably never executes. I marked it reachable because a static call graph includes it: the default loader is built at package initialisation and called through an interface.

**Unreachable**
- **uuid** (`google/uuid@v1.6.0/hash.go`, lines 50 and 58): `NewMD5` (MD5) and `NewSHA1` (SHA-1) have no callers. The app uses only `NewString`, `NewRandom` and `Parse`.
- **smithy-go MD5** (`smithy-go@v1.27.6/transport/http/md5_checksum.go:13`): `computeMD5Checksum` is called only by the content-checksum middleware. Nothing registers that middleware.
- **x/net websocket** (`x/net@v0.64.0/websocket/hybi.go:391`): the SHA-1 handshake hash is never reached because no non-test code imports the package.
- **x/oauth2 RSA** (`jws/jws.go`, lines 160 and 179, and `internal/oauth2.go`, lines 25 and 27): RSA signing, verification and key parsing are reached only through the `google` and `jws` packages, which only the anthropic `vertex` and `googlecloud` packages import. The app imports only anthropic's `bedrock` package.
- **v4a ECDSA verify** (`internal/v4a@v1.4.36/internal/crypto/ecc.go:70`): `VerifySignature` has no callers outside tests.

```json
{"claims": [
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [65, 65], "algorithm": "ECDSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "logincreds/dpop.go", "lines": [83, 83], "algorithm": "ECDSA", "what": "key", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/credentials", "file": "ssocreds/sso_cached_token.go", "lines": [32, 32], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "v4a.go", "lines": [60, 60], "algorithm": "ECDSA", "what": "key", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "v4a.go", "lines": [146, 150], "algorithm": "ECDSA", "what": "key-generation", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "v4a.go", "lines": [485, 485], "algorithm": "ECDSA", "what": "signature", "verdict": "reachable"},
{"component": "github.com/pkoukk/tiktoken-go", "file": "load.go", "lines": [53, 53], "algorithm": "SHA-1", "what": "hash", "verdict": "reachable"},
{"component": "github.com/aws/aws-sdk-go-v2/internal/v4a", "file": "internal/crypto/ecc.go", "lines": [70, 70], "algorithm": "ECDSA", "what": "signature", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [50, 50], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/google/uuid", "file": "hash.go", "lines": [58, 58], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "github.com/aws/smithy-go", "file": "transport/http/md5_checksum.go", "lines": [13, 13], "algorithm": "MD5", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/net", "file": "websocket/hybi.go", "lines": [391, 391], "algorithm": "SHA-1", "what": "hash", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [160, 160], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "jws/jws.go", "lines": [179, 179], "algorithm": "RSA", "what": "signature", "verdict": "unreachable"},
{"component": "golang.org/x/oauth2", "file": "internal/oauth2.go", "lines": [25, 27], "algorithm": "RSA", "what": "key", "verdict": "unreachable"}
]}
```