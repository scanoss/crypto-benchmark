Two uses in the dependencies are reachable from `app/cmd/opencodereview`. Fourteen are not. There was no Go toolchain, so I traced the call paths by reading source and the scanner inventory. I haven't confirmed the call paths that start from the app's own entry points beyond the files named below.

**Reachable**
- **SHA-1, `aws-sdk-go-v2/credentials` `ssocreds/sso_cached_token.go:32`.** The app calls `awsconfig.LoadDefaultConfig` (`app/internal/llm/client.go:1300`). That reaches `config/resolve_credentials.go:239` and `resolve_bearer_token.go:81`, which call `ssocreds.StandardCachedTokenFilepath`. The SHA-1 is a filename hash for the SSO token cache. The path depends on an SSO session being configured, but the call path exists.
- **ECDSA (P-256), `aws-sdk-go-v2/credentials` `logincreds/dpop.go:65`.** `LoadDefaultConfig` reaches `resolve_credentials.go:635`, which sets up the `logincreds` provider. Its request middleware calls `mkdpop` (`dpop.go:143`), and that signs with `ecdsa.Sign`. The login provider only runs when a login session is configured.

**Unreachable**
- **SHA-1, `pkoukk/tiktoken-go` `load.go:53`.** It sits in `readFileCached`, which only the default BPE loader calls. `app/internal/llm/embedded_loader.go:28` runs `InitEmbeddedLoader()` and swaps in an embedded loader, so the default loader is never used.
- **MD5 and SHA-1, `google/uuid` `hash.go:50` and `hash.go:58`.** The only uuid call I saw in the dependencies is `uuid.NewString`. Nothing calls `NewMD5` or `NewSHA1`.
- **MD5, `smithy-go` `transport/http/md5_checksum.go:13`.** Only `AddContentChecksumMiddleware` reaches it, and nothing in the build calls that.
- **ECDSA verify, `aws-sdk-go-v2/internal/v4a` `internal/crypto/ecc.go:70`.** Nothing imports the `v4a` package. The `sigv4a` strings I found elsewhere are only scheme-ID comparisons.
- **RSA sign and verify, `golang.org/x/oauth2` `jws/jws.go:160` and `:179`.** Only `oauth2/google` and `oauth2/jwt` call `jws.Encode`. The only dependency callers of those are the anthropic `vertex` and `googlecloud` packages, and the app doesn't import either.
- **SHA-1 in `golang.org/x/net` `websocket/hybi.go:391`, and HMAC-SHA1 in `xsrftoken/xsrf.go:47`.** Nothing in the app or the dependencies imports `websocket` or `xsrftoken`. I couldn't open the `xsrf.go` line to confirm it uses SHA-1, so I took it from the scanner inventory.
- **RSA key generation in `aws-sdk-go-v2/internal/awstesting/certificate_utils.go:82` and `:133`.** These are test helpers.
- **ECDSA key generation in the otlpmetricgrpc and otlpmetrichttp `internal/otest/collector.go:421`.** These are test helpers.
- **SHA-1 in `protobuf/internal/cmd/generate-corpus/main.go:117`, `:125` and `:133`.** This is a standalone tool that the app doesn't use.

I found no DSA, Ed25519, X25519 or ECDH uses in the dependencies.

```json
{"claims": [
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"ssocreds/sso_cached_token.go","lines":[32,32],"algorithm":"SHA-1","what":"hash","verdict":"reachable"},
{"component":"github.com/aws/aws-sdk-go-v2/credentials","file":"logincreds/dpop.go","lines":[65,65],"algorithm":"ECDSA","what":"signature","verdict":"reachable"},
{"component":"github.com/pkoukk/tiktoken-go","file":"load.go","lines":[53,53],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[50,50],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/google/uuid","file":"hash.go","lines":[58,58],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/smithy-go","file":"transport/http/md5_checksum.go","lines":[13,13],"algorithm":"MD5","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2/internal/v4a","file":"internal/crypto/ecc.go","lines":[70,70],"algorithm":"ECDSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[160,160],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/oauth2","file":"jws/jws.go","lines":[179,179],"algorithm":"RSA","what":"signature","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"websocket/hybi.go","lines":[391,391],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"golang.org/x/net","file":"xsrftoken/xsrf.go","lines":[47,47],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[82,82],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"github.com/aws/aws-sdk-go-v2","file":"internal/awstesting/certificate_utils.go","lines":[133,133],"algorithm":"RSA","what":"key-generation","verdict":"unreachable"},
{"component":"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc","file":"internal/otest/collector.go","lines":[421,421],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp","file":"internal/otest/collector.go","lines":[421,421],"algorithm":"ECDSA","what":"key-generation","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[117,117],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[125,125],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"},
{"component":"google.golang.org/protobuf","file":"internal/cmd/generate-corpus/main.go","lines":[133,133],"algorithm":"SHA-1","what":"hash","verdict":"unreachable"}
]}
```