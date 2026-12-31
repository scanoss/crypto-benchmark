# Suite E real dependencies: coverage

Written by `cbench real-score`. Recalls are pooled over the runs.

## Recall

All labels.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 27 | 0.553 (443/801) | 0.439 (352/801) | 0.546 (437/801) | 0.433 (347/801) |

Computed labels alone.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 27 | 0.464 (220/474) | 0.371 (176/474) | 0.462 (219/474) | 0.371 (176/474) |

Uses the application reaches.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 27 | 0.503 (98/195) | 0.374 (73/195) | 0.482 (94/195) | 0.359 (70/195) |

Uses it never reaches.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 27 | 0.569 (345/606) | 0.460 (279/606) | 0.566 (343/606) | 0.457 (277/606) |

## Recall by language

go.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 15 | 0.560 (267/477) | 0.426 (203/477) | 0.558 (266/477) | 0.426 (203/477) |

java.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 6 | 0.386 (81/210) | 0.324 (68/210) | 0.386 (81/210) | 0.324 (68/210) |

python.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 6 | 0.833 (95/114) | 0.711 (81/114) | 0.789 (90/114) | 0.667 (76/114) |

## Recall by entry

`go-r-gitea`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 3 | 0.407 (61/150) | 0.347 (52/150) | 0.407 (61/150) | 0.347 (52/150) |

`go-r-memos`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 3 | 0.773 (58/75) | 0.733 (55/75) | 0.760 (57/75) | 0.733 (55/75) |

`go-r-open-code-review`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 3 | 0.636 (21/33) | 0.606 (20/33) | 0.636 (21/33) | 0.606 (20/33) |

`go-r-prometheus`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 3 | 0.568 (63/111) | 0.523 (58/111) | 0.568 (63/111) | 0.523 (58/111) |

`go-r-rclone`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 3 | 0.593 (64/108) | 0.167 (18/108) | 0.593 (64/108) | 0.167 (18/108) |

`java-r-conductor`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 3 | 0.231 (27/117) | 0.179 (21/117) | 0.231 (27/117) | 0.179 (21/117) |

`java-r-halo`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 3 | 0.581 (54/93) | 0.505 (47/93) | 0.581 (54/93) | 0.505 (47/93) |

`python-r-moneyprinterturbo`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 3 | 0.833 (50/60) | 0.683 (41/60) | 0.783 (47/60) | 0.633 (38/60) |

`python-r-strix`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 3 | 0.833 (45/54) | 0.741 (40/54) | 0.796 (43/54) | 0.704 (38/54) |

## Claims

Precision counts a claim as right when its lines call a cryptographic package. The next column asks only for a file that does.

| Arm | Claims | Precision, exact line | Precision, file | No such file | Ignored | Runs without a claims block |
|---|---|---|---|---|---|---|
| C | 1522 | 0.873 (1329/1522) | 0.978 (1489/1522) | 11 | 464 | 0 |

## Per-run distributions

Median [minimum, maximum]. Precision excludes runs without in-scope claims.

| Arm | Named recall | Exact recall | Claim precision | Runs with precision |
|---|---|---|---|---|
| C | 0.636 [0.103, 0.850] | 0.636 [0.103, 0.833] | 0.930 [0.695, 1.000] | 27/27 |

## Where matches stop

Each expected site in each run is counted once. The last column is a complete match. A missing verdict counts as incorrect.

| Arm | No named match | Named only, lines missed | Exact, verdict missed | Exact, right verdict |
|---|---|---|---|---|
| C | 358 | 6 | 90 | 347 |

## Cost, time and tool calls

Median and range per run. The scan is not included.

| Arm | USD | Seconds | Tool calls | Not ok |
|---|---|---|---|---|
| C | 0.412 [0.167, 0.955] | 115.9 [36.0, 293.7] | 17 [7, 42] | 0 |

## Items

Times each item was named and given at its exact line, both with the right verdict, by arm.

| Entry | Use | Algorithm | Label | From | C named | C exact |
|---|---|---|---|---|---|---|
| `go-r-gitea` | `github.com/ProtonMail/go-crypto@v1.5.2` `brainpool/rcurve.go:73` | EC | unreachable | annotators | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/curve_info.go:26` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/curve_info.go:32` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/curve_info.go:38` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/generic.go:93` | EC | unreachable | annotators | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/generic.go:130` | ECDSA | reachable | annotators | 3/3 | 3/3 |
| `go-r-gitea` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/packet/encrypted_key.go:471` | RSA | unreachable | computed | 3/3 | 3/3 |
| `go-r-gitea` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/packet/private_key.go:981` | RSA | reachable | annotators | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/packet/public_key.go:1050` | DSA | reachable | annotators | 3/3 | 3/3 |
| `go-r-gitea` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/packet/symmetrically_encrypted_mdc.go:251` | SHA-1 | unreachable | computed | 2/3 | 2/3 |
| `go-r-gitea` | `github.com/caddyserver/certmagic@v0.25.6` `account.go:105` | ECDSA | reachable | annotators | 3/3 | 3/3 |
| `go-r-gitea` | `github.com/caddyserver/certmagic@v0.25.6` `crypto.go:379` | ECDSA | unreachable | annotators | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/go-sql-driver/mysql@v1.11.0` `auth_parsec.go:74` | Ed25519 | reachable | annotators | 3/3 | 3/3 |
| `go-r-gitea` | `github.com/go-sql-driver/mysql@v1.11.0` `auth_sha256.go:144` | RSA | reachable | annotators | 2/3 | 2/3 |
| `go-r-gitea` | `github.com/go-webauthn/webauthn@v0.18.2` `protocol/webauthncose/webauthncose.go:250` | ECDH | unreachable | annotators | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/go-webauthn/webauthn@v0.18.2` `protocol/webauthncose/webauthncose.go:256` | ECDH | unreachable | annotators | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/go-webauthn/webauthn@v0.18.2` `protocol/webauthncose/webauthncose.go:378` | EC | reachable | annotators | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/golang-jwt/jwt/v5@v5.4.0` `rsa_pss.go:127` | RSA | unreachable | annotators | 3/3 | 3/3 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `legacy/tpm2/constants.go:436` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `legacy/tpm2/constants.go:437` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `legacy/tpm2/constants.go:438` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `legacy/tpm2/constants.go:439` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/crypto.go:46` | RSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/crypto.go:139` | EC | unreachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/crypto.go:141` | EC | unreachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/crypto.go:143` | EC | unreachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/crypto.go:165` | ECDSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/crypto.go:170` | ECDH | unreachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/crypto.go:171` | ECDH | unreachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/crypto.go:181` | ECDH | unreachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/crypto.go:184` | ECDH | unreachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/crypto.go:187` | ECDH | unreachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/labeled_kem_ecc.go:52` | ECDH | unreachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/labeled_kem_ecc.go:62` | ECDH | unreachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/labeled_kem_ecc.go:62` | ECDH | unreachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/labeled_kem_ecc.go:79` | ECDH | unreachable | computed | 1/3 | 1/3 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/labeled_kem_ecc.go:83` | ECDH | unreachable | computed | 1/3 | 1/3 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/labeled_kem_rsa.go:97` | RSA | unreachable | computed | 1/3 | 1/3 |
| `go-r-gitea` | `github.com/google/uuid@v1.6.0` `hash.go:50` | MD5 | unreachable | computed | 3/3 | 3/3 |
| `go-r-gitea` | `github.com/google/uuid@v1.6.0` `hash.go:58` | SHA-1 | unreachable | computed | 3/3 | 3/3 |
| `go-r-gitea` | `github.com/miekg/dns@v1.1.73` `dnssec.go:455` | ECDSA | unreachable | annotators | 3/3 | 3/3 |
| `go-r-gitea` | `github.com/miekg/dns@v1.1.73` `dnssec_keygen.go:68` | Ed25519 | unreachable | annotators | 2/3 | 2/3 |
| `go-r-gitea` | `github.com/minio/md5-simd@v1.1.2` `md5.go:42` | MD5 | reachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/minio/minio-go/v7@v7.4.1` `utils.go:646` | MD5 | reachable | computed | 0/3 | 0/3 |
| `go-r-gitea` | `github.com/mrjones/oauth@v0.0.0-20190623134757-126b35219450` `oauth.go:1160` | RSA | unreachable | computed | 3/3 | 3/3 |
| `go-r-gitea` | `github.com/mrjones/oauth@v0.0.0-20190623134757-126b35219450` `oauth.go:1188` | RSA | unreachable | computed | 3/3 | 3/3 |
| `go-r-gitea` | `github.com/redis/go-redis/v9@v9.24.1` `script.go:47` | SHA-1 | unreachable | computed | 2/3 | 2/3 |
| `go-r-gitea` | `golang.org/x/oauth2@v0.38.0` `jws/jws.go:160` | RSA | unreachable | computed | 2/3 | 2/3 |
| `go-r-gitea` | `golang.org/x/oauth2@v0.38.0` `jws/jws.go:179` | RSA | unreachable | computed | 3/3 | 3/3 |
| `go-r-gitea` | `xorm.io/xorm@v1.4.3` `caches/encode.go:18` | MD5 | unreachable | computed | 3/3 | 3/3 |
| `go-r-memos` | `cloud.google.com/go/auth@v0.23.1` `internal/jwt/jwt.go:195` | RSA | unreachable | computed | 3/3 | 3/3 |
| `go-r-memos` | `cloud.google.com/go/auth@v0.23.1` `internal/jwt/jwt.go:202` | ECDSA | unreachable | computed | 3/3 | 3/3 |
| `go-r-memos` | `github.com/aws/aws-sdk-go-v2/credentials@v1.21.4` `logincreds/dpop.go:65` | ECDSA | unreachable | annotators | 2/3 | 2/3 |
| `go-r-memos` | `github.com/aws/aws-sdk-go-v2/credentials@v1.21.4` `ssocreds/sso_cached_token.go:32` | SHA-1 | unreachable | annotators | 2/3 | 2/3 |
| `go-r-memos` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13` `internal/crypto/ecc.go:29` | EC | unreachable | computed | 0/3 | 0/3 |
| `go-r-memos` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13` `internal/crypto/ecc.go:49` | EC | unreachable | computed | 0/3 | 0/3 |
| `go-r-memos` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13` `internal/crypto/ecc.go:70` | ECDSA | unreachable | computed | 3/3 | 3/3 |
| `go-r-memos` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13` `v4a.go:60` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-memos` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13` `v4a.go:62` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-memos` | `github.com/aws/aws-sdk-go-v2/service/internal/checksum@v1.11.14` `algorithms.go:165` | MD5 | unreachable | computed | 3/3 | 3/3 |
| `go-r-memos` | `github.com/aws/smithy-go@v1.28.10` `transport/http/md5_checksum.go:13` | MD5 | unreachable | computed | 3/3 | 3/3 |
| `go-r-memos` | `github.com/coder/websocket@v1.8.15` `accept.go:373` | SHA-1 | unreachable | computed | 3/3 | 3/3 |
| `go-r-memos` | `github.com/go-sql-driver/mysql@v1.10.2` `auth.go:228` | RSA | reachable | annotators | 3/3 | 3/3 |
| `go-r-memos` | `github.com/golang-jwt/jwt/v5@v5.3.1` `ecdsa.go:83` | ECDSA | unreachable | annotators | 3/3 | 3/3 |
| `go-r-memos` | `github.com/golang-jwt/jwt/v5@v5.3.1` `ed25519.go:49` | Ed25519 | unreachable | annotators | 3/3 | 3/3 |
| `go-r-memos` | `github.com/golang-jwt/jwt/v5@v5.3.1` `rsa.go:88` | RSA | unreachable | annotators | 3/3 | 3/3 |
| `go-r-memos` | `github.com/golang-jwt/jwt/v5@v5.3.1` `rsa_pss.go:103` | RSA | unreachable | annotators | 3/3 | 3/3 |
| `go-r-memos` | `github.com/golang-jwt/jwt/v5@v5.3.1` `rsa_pss.go:127` | RSA | unreachable | annotators | 3/3 | 3/3 |
| `go-r-memos` | `github.com/google/uuid@v1.6.0` `hash.go:50` | MD5 | unreachable | computed | 3/3 | 3/3 |
| `go-r-memos` | `github.com/google/uuid@v1.6.0` `hash.go:58` | SHA-1 | unreachable | computed | 3/3 | 3/3 |
| `go-r-memos` | `github.com/googleapis/enterprise-certificate-proxy@v0.3.21` `client/client.go:210` | RSA | unreachable | annotators | 0/3 | 0/3 |
| `go-r-memos` | `github.com/googleapis/enterprise-certificate-proxy@v0.3.21` `client/client.go:211` | RSA | unreachable | annotators | 0/3 | 0/3 |
| `go-r-memos` | `github.com/gorilla/websocket@v1.5.3` `util.go:20` | SHA-1 | unreachable | computed | 3/3 | 3/3 |
| `go-r-memos` | `github.com/lib/pq@v1.12.3` `conn.go:1482` | MD5 | reachable | annotators | 3/3 | 3/3 |
| `go-r-memos` | `github.com/lithammer/shortuuid/v4@v4.3.0` `shortuuid.go:72` | SHA-1 | reachable | annotators | 3/3 | 3/3 |
| `go-r-open-code-review` | `github.com/aws/aws-sdk-go-v2/credentials@v1.19.34` `logincreds/dpop.go:65` | ECDSA | reachable | annotators | 3/3 | 3/3 |
| `go-r-open-code-review` | `github.com/aws/aws-sdk-go-v2/credentials@v1.19.34` `ssocreds/sso_cached_token.go:32` | SHA-1 | reachable | annotators | 3/3 | 3/3 |
| `go-r-open-code-review` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.4.36` `internal/crypto/ecc.go:29` | EC | unreachable | computed | 0/3 | 0/3 |
| `go-r-open-code-review` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.4.36` `internal/crypto/ecc.go:49` | EC | unreachable | computed | 0/3 | 0/3 |
| `go-r-open-code-review` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.4.36` `internal/crypto/ecc.go:70` | ECDSA | unreachable | computed | 3/3 | 3/3 |
| `go-r-open-code-review` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.4.36` `v4a.go:60` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-open-code-review` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.4.36` `v4a.go:62` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-open-code-review` | `github.com/aws/smithy-go@v1.27.6` `transport/http/md5_checksum.go:13` | MD5 | unreachable | computed | 3/3 | 3/3 |
| `go-r-open-code-review` | `github.com/google/uuid@v1.6.0` `hash.go:50` | MD5 | unreachable | computed | 3/3 | 3/3 |
| `go-r-open-code-review` | `github.com/google/uuid@v1.6.0` `hash.go:58` | SHA-1 | unreachable | computed | 3/3 | 3/3 |
| `go-r-open-code-review` | `github.com/pkoukk/tiktoken-go@v0.1.8` `load.go:53` | SHA-1 | unreachable | annotators | 2/3 | 2/3 |
| `go-r-prometheus` | `cloud.google.com/go/auth@v0.24.1-0.20261001053825-dbc26066f70a` `internal/jwt/jwt.go:195` | RSA | unreachable | computed | 2/3 | 2/3 |
| `go-r-prometheus` | `cloud.google.com/go/auth@v0.24.1-0.20261001053825-dbc26066f70a` `internal/jwt/jwt.go:202` | ECDSA | unreachable | computed | 2/3 | 2/3 |
| `go-r-prometheus` | `github.com/AzureAD/microsoft-authentication-library-for-go@v1.10.1` `apps/internal/oauth/ops/accesstokens/accesstokens.go:161` | SHA-1 | reachable | annotators | 2/3 | 2/3 |
| `go-r-prometheus` | `github.com/AzureAD/microsoft-authentication-library-for-go@v1.10.1` `apps/managedidentity/servicefabric.go:120` | SHA-1 | reachable | annotators | 3/3 | 3/3 |
| `go-r-prometheus` | `github.com/aws/aws-sdk-go-v2/credentials@v1.21.4` `ssocreds/sso_cached_token.go:32` | SHA-1 | reachable | annotators | 3/3 | 3/3 |
| `go-r-prometheus` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13` `internal/crypto/ecc.go:29` | EC | unreachable | computed | 0/3 | 0/3 |
| `go-r-prometheus` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13` `internal/crypto/ecc.go:49` | EC | unreachable | computed | 0/3 | 0/3 |
| `go-r-prometheus` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13` `internal/crypto/ecc.go:70` | ECDSA | unreachable | computed | 3/3 | 3/3 |
| `go-r-prometheus` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13` `v4a.go:60` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-prometheus` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13` `v4a.go:62` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-prometheus` | `github.com/aws/smithy-go@v1.28.10` `transport/http/md5_checksum.go:13` | MD5 | unreachable | computed | 3/3 | 3/3 |
| `go-r-prometheus` | `github.com/go-zookeeper/zk@v1.0.4` `util.go:29` | SHA-1 | unreachable | computed | 3/3 | 3/3 |
| `go-r-prometheus` | `github.com/golang-jwt/jwt/v5@v5.3.1` `rsa.go:88` | RSA | reachable | annotators | 3/3 | 3/3 |
| `go-r-prometheus` | `github.com/google/uuid@v1.6.0` `hash.go:50` | MD5 | unreachable | computed | 3/3 | 3/3 |
| `go-r-prometheus` | `github.com/google/uuid@v1.6.0` `hash.go:58` | SHA-1 | unreachable | computed | 3/3 | 3/3 |
| `go-r-prometheus` | `github.com/gophercloud/gophercloud/v2@v2.16.0` `openstack/compute/v2/servers/results.go:124` | RSA | unreachable | computed | 3/3 | 3/3 |
| `go-r-prometheus` | `github.com/miekg/dns@v1.1.73` `dnssec.go:441` | RSA | unreachable | annotators | 3/3 | 3/3 |
| `go-r-prometheus` | `github.com/miekg/dns@v1.1.73` `dnssec_keygen.go:57` | EC | unreachable | annotators | 0/3 | 0/3 |
| `go-r-prometheus` | `github.com/miekg/dns@v1.1.73` `dnssec_keygen.go:59` | EC | unreachable | annotators | 0/3 | 0/3 |
| `go-r-prometheus` | `github.com/miekg/dns@v1.1.73` `dnssec_keygen.go:61` | ECDSA | unreachable | annotators | 3/3 | 3/3 |
| `go-r-prometheus` | `github.com/miekg/dns@v1.1.73` `sig0.go:178` | ECDSA | unreachable | annotators | 3/3 | 3/3 |
| `go-r-prometheus` | `github.com/miekg/dns@v1.1.73` `sig0.go:186` | Ed25519 | unreachable | annotators | 3/3 | 3/3 |
| `go-r-prometheus` | `github.com/oracle/oci-go-sdk/v65@v65.132.0` `common/auth/federation_client.go:644` | RSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-prometheus` | `github.com/oracle/oci-go-sdk/v65@v65.132.0` `common/auth/federation_client.go:665` | RSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-prometheus` | `github.com/oracle/oci-go-sdk/v65@v65.132.0` `common/auth/federation_client.go:707` | RSA | reachable | annotators | 0/3 | 0/3 |
| `go-r-prometheus` | `github.com/oracle/oci-go-sdk/v65@v65.132.0` `common/auth/federation_client.go:763` | RSA | unreachable | computed | 2/3 | 2/3 |
| `go-r-prometheus` | `github.com/oracle/oci-go-sdk/v65@v65.132.0` `common/auth/federation_client.go:768` | RSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-prometheus` | `github.com/oracle/oci-go-sdk/v65@v65.132.0` `common/auth/federation_client.go:961` | RSA | unreachable | computed | 1/3 | 1/3 |
| `go-r-prometheus` | `github.com/oracle/oci-go-sdk/v65@v65.132.0` `common/auth/utils.go:109` | RSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-prometheus` | `github.com/oracle/oci-go-sdk/v65@v65.132.0` `common/auth/workload_identity_federation.go:173` | RSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-prometheus` | `github.com/oracle/oci-go-sdk/v65@v65.132.0` `common/auth/workload_identity_federation.go:178` | MD5 | unreachable | computed | 2/3 | 2/3 |
| `go-r-prometheus` | `github.com/oracle/oci-go-sdk/v65@v65.132.0` `common/http_signer.go:301` | RSA | unreachable | annotators | 0/3 | 0/3 |
| `go-r-prometheus` | `golang.org/x/oauth2@v0.38.0` `jws/jws.go:179` | RSA | unreachable | computed | 3/3 | 3/3 |
| `go-r-prometheus` | `k8s.io/client-go@v0.37.3` `util/cert/cert.go:173` | RSA | unreachable | computed | 2/3 | 2/3 |
| `go-r-prometheus` | `k8s.io/client-go@v0.37.3` `util/cert/cert.go:206` | RSA | unreachable | computed | 1/3 | 1/3 |
| `go-r-prometheus` | `k8s.io/client-go@v0.37.3` `util/keyutil/key.go:46` | ECDSA | unreachable | computed | 2/3 | 2/3 |
| `go-r-prometheus` | `k8s.io/client-go@v0.37.3` `util/keyutil/key.go:46` | EC | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `cloud.google.com/go/auth@v0.24.1-0.20261001053825-dbc26066f70a` `internal/jwt/jwt.go:195` | RSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `cloud.google.com/go/auth@v0.24.1-0.20261001053825-dbc26066f70a` `internal/jwt/jwt.go:202` | ECDSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/FilenCloudDienste/filen-sdk-go@v0.0.42` `filen/crypto/crypto.go:525` | RSA | unreachable | annotators | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/FilenCloudDienste/filen-sdk-go@v0.0.42` `filen/crypto/crypto.go:551` | SHA-1 | reachable | annotators | 2/3 | 2/3 |
| `go-r-rclone` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/curve_info.go:26` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/curve_info.go:32` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/curve_info.go:38` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/generic.go:90` | EC | reachable | annotators | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/generic.go:98` | EC | reachable | annotators | 1/3 | 1/3 |
| `go-r-rclone` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/key_generation.go:441` | RSA | unreachable | annotators | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/ProtonMail/go-srp@v0.0.7` `challenge.go:59` | X25519 | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.6` `internal/crypto/ecc.go:29` | EC | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.6` `internal/crypto/ecc.go:49` | EC | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.6` `internal/crypto/ecc.go:70` | ECDSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.6` `v4a.go:60` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.6` `v4a.go:62` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/aws/aws-sdk-go-v2/service/internal/checksum@v1.11.7` `algorithms.go:165` | MD5 | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/colinmarc/hdfs/v2@v2.4.0` `internal/transfer/digest_md5.go:158` | MD5 | reachable | annotators | 3/3 | 3/3 |
| `go-r-rclone` | `github.com/colinmarc/hdfs/v2@v2.4.0` `internal/transfer/digest_md5.go:171` | MD5 | reachable | annotators | 2/3 | 2/3 |
| `go-r-rclone` | `github.com/golang-jwt/jwt/v5@v5.3.1` `rsa.go:65` | RSA | unreachable | annotators | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/golang-jwt/jwt/v5@v5.3.1` `rsa_pss.go:103` | RSA | unreachable | annotators | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/google/uuid@v1.6.0` `hash.go:50` | MD5 | unreachable | computed | 2/3 | 2/3 |
| `go-r-rclone` | `github.com/google/uuid@v1.6.0` `hash.go:58` | SHA-1 | unreachable | computed | 2/3 | 2/3 |
| `go-r-rclone` | `github.com/ncw/swift/v2@v2.0.5` `swift.go:1566` | MD5 | unreachable | annotators | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/oracle/oci-go-sdk/v65@v65.127.0` `common/auth/federation_client.go:763` | RSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/oracle/oci-go-sdk/v65@v65.127.0` `common/auth/federation_client.go:768` | RSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/oracle/oci-go-sdk/v65@v65.127.0` `common/auth/federation_client.go:961` | RSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/oracle/oci-go-sdk/v65@v65.127.0` `common/auth/utils.go:109` | RSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/oracle/oci-go-sdk/v65@v65.127.0` `common/auth/workload_identity_federation.go:173` | RSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/oracle/oci-go-sdk/v65@v65.127.0` `common/auth/workload_identity_federation.go:178` | MD5 | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/rclone/gofakes3@v0.0.12` `sse.go:49` | MD5 | reachable | annotators | 3/3 | 3/3 |
| `go-r-rclone` | `golang.org/x/oauth2@v0.37.0` `jws/jws.go:179` | RSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `storj.io/common@v0.0.0-20260818140313-d38275a3768b` `pkcrypto/signing.go:33` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `storj.io/common@v0.0.0-20260818140313-d38275a3768b` `pkcrypto/signing.go:54` | RSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `storj.io/common@v0.0.0-20260818140313-d38275a3768b` `pkcrypto/signing.go:93` | RSA | reachable | annotators | 3/3 | 3/3 |
| `go-r-rclone` | `storj.io/common@v0.0.0-20260818140313-d38275a3768b` `storj/piecekey.go:30` | Ed25519 | unreachable | computed | 0/3 | 0/3 |
| `java-r-conductor` | `com.azure:azure-storage-common@12.24.1` `com/azure/storage/common/implementation/UploadUtils.java:165` | MD5 | unreachable | annotators | 0/3 | 0/3 |
| `java-r-conductor` | `com.datastax.cassandra:cassandra-driver-core@3.10.2` `com/datastax/driver/core/PagingState.java:88` | MD5 | unreachable | computed | 1/3 | 1/3 |
| `java-r-conductor` | `com.datastax.cassandra:cassandra-driver-core@3.10.2` `com/datastax/driver/core/Token.java:566` | MD5 | reachable | annotators | 0/3 | 0/3 |
| `java-r-conductor` | `com.google.auth:google-auth-library-oauth2-http@1.42.1` `com/google/auth/oauth2/TokenVerifier.java:399` | RSA | unreachable | computed | 1/3 | 1/3 |
| `java-r-conductor` | `com.google.auth:google-auth-library-oauth2-http@1.42.1` `com/google/auth/oauth2/TokenVerifier.java:411` | EC | unreachable | computed | 0/3 | 0/3 |
| `java-r-conductor` | `com.google.auth:google-auth-library-oauth2-http@1.42.1` `com/google/auth/oauth2/TokenVerifier.java:415` | EC | unreachable | computed | 1/3 | 1/3 |
| `java-r-conductor` | `com.google.cloud:google-cloud-core@2.36.1` `com/google/cloud/testing/BaseEmulatorHelper.java:459` | MD5 | unreachable | computed | 0/3 | 0/3 |
| `java-r-conductor` | `com.google.http-client:google-http-client@2.1.0` `com/google/api/client/util/SecurityUtils.java:124` | SHA1withRSA | unreachable | computed | 2/3 | 2/3 |
| `java-r-conductor` | `com.google.oauth-client:google-oauth-client@1.35.0` `com/google/api/client/auth/oauth/OAuthHmacSigner.java:60` | HmacSHA1 | unreachable | computed | 0/3 | 0/3 |
| `java-r-conductor` | `com.google.oauth-client:google-oauth-client@1.35.0` `com/google/api/client/auth/openidconnect/IdTokenVerifier.java:675` | RSA | unreachable | computed | 0/3 | 0/3 |
| `java-r-conductor` | `com.google.oauth-client:google-oauth-client@1.35.0` `com/google/api/client/auth/openidconnect/IdTokenVerifier.java:687` | EC | unreachable | computed | 0/3 | 0/3 |
| `java-r-conductor` | `com.google.oauth-client:google-oauth-client@1.35.0` `com/google/api/client/auth/openidconnect/IdTokenVerifier.java:691` | EC | unreachable | computed | 0/3 | 0/3 |
| `java-r-conductor` | `com.mysql:mysql-connector-j@9.7.0` `com/mysql/cj/protocol/ExportControlled.java:255` | RSA | reachable | annotators | 0/3 | 0/3 |
| `java-r-conductor` | `com.mysql:mysql-connector-j@9.7.0` `com/mysql/cj/protocol/ExportControlled.java:319` | SHA256withRSA | reachable | annotators | 0/3 | 0/3 |
| `java-r-conductor` | `com.mysql:mysql-connector-j@9.7.0` `com/mysql/cj/sasl/ScramSha1SaslClient.java:81` | SHA-1 | reachable | annotators | 0/3 | 0/3 |
| `java-r-conductor` | `com.rabbitmq:amqp-client@5.38.0` `com/rabbitmq/client/PemReader.java:219` | DSA | unreachable | annotators | 0/3 | 0/3 |
| `java-r-conductor` | `commons-io:commons-io@2.18.0` `org/apache/commons/io/input/MessageDigestCalculatingInputStream.java:197` | MD5 | unreachable | computed | 0/3 | 0/3 |
| `java-r-conductor` | `io.nats:jnats@2.27.0` `io/nats/client/support/WebSocket.java:133` | SHA-1 | reachable | annotators | 0/3 | 0/3 |
| `java-r-conductor` | `io.netty:netty-codec-http@4.2.17.Final` `io/netty/handler/codec/http/websocketx/WebSocketUtil.java:37` | MD5 | unreachable | annotators | 1/3 | 1/3 |
| `java-r-conductor` | `org.apache.httpcomponents.client5:httpclient5@5.6.4` `org/apache/hc/client5/http/impl/auth/NTLMEngineImpl.java:1828` | MD5 | unreachable | computed | 1/3 | 1/3 |
| `java-r-conductor` | `org.apache.httpcomponents:httpclient@4.5.14` `org/apache/http/impl/auth/NTLMEngineImpl.java:1848` | MD5 | unreachable | annotators | 0/3 | 0/3 |
| `java-r-conductor` | `org.apache.kafka:kafka-clients@4.2.1` `org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java:82` | RSA | unreachable | computed | 0/3 | 0/3 |
| `java-r-conductor` | `org.apache.kafka:kafka-clients@4.2.1` `org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java:88` | SHA256withRSA | unreachable | computed | 1/3 | 1/3 |
| `java-r-conductor` | `org.apache.kafka:kafka-clients@4.2.1` `org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java:90` | SHA256withECDSA | unreachable | computed | 0/3 | 0/3 |
| `java-r-conductor` | `org.apache.logging.log4j:log4j-core@2.25.5` `org/apache/logging/log4j/core/util/NameUtil.java:59` | MD5 | unreachable | computed | 2/3 | 2/3 |
| `java-r-conductor` | `org.apache.tomcat.embed:tomcat-embed-core@11.0.25` `org/apache/tomcat/util/net/jsse/PEMFile.java:591` | MD5 | unreachable | annotators | 1/3 | 1/3 |
| `java-r-conductor` | `org.graalvm.truffle:truffle-api@25.0.5` `com/oracle/truffle/api/impl/asm/commons/SerialVersionUIDAdder.java:427` | SHA | unreachable | computed | 0/3 | 0/3 |
| `java-r-conductor` | `org.mongodb:mongodb-driver-core@5.8.1` `com/mongodb/internal/HexUtils.java:54` | MD5 | reachable | annotators | 0/3 | 0/3 |
| `java-r-conductor` | `org.redisson:redisson@3.22.0` `org/redisson/RedissonSortedSet.java:138` | SHA-1 | unreachable | annotators | 1/3 | 1/3 |
| `java-r-conductor` | `org.springframework.boot:spring-boot@4.1.1` `org/springframework/boot/system/ApplicationTemp.java:204` | SHA-1 | reachable | annotators | 3/3 | 3/3 |
| `java-r-conductor` | `org.springframework.security:spring-security-core@7.1.1` `org/springframework/security/converter/RsaKeyConverters.java:154` | RSA | unreachable | computed | 0/3 | 0/3 |
| `java-r-conductor` | `org.springframework.security:spring-security-crypto@7.1.1` `org/springframework/security/crypto/encrypt/KeyStoreKeyFactory.java:89` | RSA | unreachable | computed | 0/3 | 0/3 |
| `java-r-conductor` | `org.springframework.security:spring-security-crypto@7.1.1` `org/springframework/security/crypto/encrypt/RsaKeyHelper.java:93` | RSA | unreachable | computed | 0/3 | 0/3 |
| `java-r-conductor` | `org.springframework.security:spring-security-crypto@7.1.1` `org/springframework/security/crypto/encrypt/RsaKeyHelper.java:156` | RSA | unreachable | computed | 1/3 | 1/3 |
| `java-r-conductor` | `org.springframework.security:spring-security-crypto@7.1.1` `org/springframework/security/crypto/encrypt/RsaKeyHelper.java:249` | RSA | unreachable | computed | 0/3 | 0/3 |
| `java-r-conductor` | `org.springframework.security:spring-security-crypto@7.1.1` `org/springframework/security/crypto/password/LdapShaPasswordEncoder.java:113` | SHA | unreachable | computed | 0/3 | 0/3 |
| `java-r-conductor` | `org.xerial:sqlite-jdbc@3.53.2.1` `org/sqlite/SQLiteJDBCLoader.java:139` | MD5 | unreachable | annotators | 1/3 | 1/3 |
| `java-r-conductor` | `redis.clients:jedis@7.4.1` `redis/clients/jedis/util/Hashing.java:24` | MD5 | unreachable | computed | 3/3 | 3/3 |
| `java-r-conductor` | `software.amazon.awssdk:utils@2.51.2` `software/amazon/awssdk/utils/Md5Utils.java:47` | MD5 | unreachable | annotators | 1/3 | 1/3 |
| `java-r-halo` | `com.h2database:h2@2.5.252` `org/h2/security/CipherFactory.java:158` | RSA | unreachable | annotators | 2/3 | 2/3 |
| `java-r-halo` | `com.j256.two-factor-auth:two-factor-auth@1.3` `com/j256/twofactorauth/TimeBasedOneTimePasswordUtil.java:559` | HmacSHA1 | reachable | annotators | 2/3 | 2/3 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/crypto/ECDH1PUEncrypter.java:265` | EC | unreachable | computed | 2/3 | 2/3 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/crypto/ECDH1PUEncrypter.java:267` | EC | unreachable | computed | 0/3 | 0/3 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/crypto/ECDHEncrypter.java:255` | EC | unreachable | computed | 3/3 | 3/3 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/crypto/ECDHEncrypter.java:257` | EC | unreachable | computed | 0/3 | 0/3 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/crypto/impl/ECDH.java:169` | ECDH | unreachable | annotators | 3/3 | 3/3 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/jwk/ECKey.java:1702` | EC | unreachable | annotators | 2/3 | 2/3 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/jwk/ECKey.java:1767` | EC | unreachable | annotators | 2/3 | 2/3 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/jwk/PEMEncodedKeyParser.java:146` | RSA | unreachable | computed | 3/3 | 3/3 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/jwk/RSAKey.java:2811` | RSA | reachable | annotators | 3/3 | 3/3 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/jwk/gen/ECKeyGenerator.java:79` | EC | unreachable | computed | 2/3 | 2/3 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/jwk/gen/ECKeyGenerator.java:81` | EC | unreachable | computed | 0/3 | 0/3 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/jwk/gen/ECKeyGenerator.java:83` | EC | unreachable | computed | 1/3 | 1/3 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java:91` | RSA | reachable | annotators | 2/3 | 2/3 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/util/X509CertUtils.java:280` | SHA-1 | unreachable | computed | 2/3 | 2/3 |
| `java-r-halo` | `commons-io:commons-io@2.22.0` `org/apache/commons/io/input/MessageDigestCalculatingInputStream.java:198` | MD5 | unreachable | computed | 0/3 | 0/3 |
| `java-r-halo` | `io.asyncer:r2dbc-mysql@1.4.3` `io/asyncer/r2dbc/mysql/authentication/MySqlAuthProvider.java:174` | RSA/ECB/OAEPWithSHA-1AndMGF1Padding | reachable | annotators | 0/3 | 0/3 |
| `java-r-halo` | `org.mariadb:r2dbc-mariadb@1.4.2` `org/mariadb/r2dbc/authentication/standard/ParsecPasswordPlugin.java:102` | Ed25519 | reachable | annotators | 0/3 | 0/3 |
| `java-r-halo` | `org.mariadb:r2dbc-mariadb@1.4.2` `org/mariadb/r2dbc/message/client/NativePasswordPacket.java:35` | SHA-1 | reachable | annotators | 0/3 | 0/3 |
| `java-r-halo` | `org.postgresql:postgresql@42.7.14` `org/postgresql/util/PasswordUtil.java:121` | MD5 | unreachable | computed | 2/3 | 2/3 |
| `java-r-halo` | `org.springframework.boot:spring-boot@4.2.0` `org/springframework/boot/system/ApplicationTemp.java:197` | SHA-1 | unreachable | computed | 2/3 | 2/3 |
| `java-r-halo` | `org.springframework.security:spring-security-core@7.2.0` `org/springframework/security/converter/RsaKeyConverters.java:154` | RSA | unreachable | annotators | 2/3 | 2/3 |
| `java-r-halo` | `org.springframework.security:spring-security-crypto@7.2.0` `org/springframework/security/crypto/encrypt/KeyStoreKeyFactory.java:91` | RSA | unreachable | computed | 2/3 | 2/3 |
| `java-r-halo` | `org.springframework.security:spring-security-crypto@7.2.0` `org/springframework/security/crypto/encrypt/RsaKeyHelper.java:93` | RSA | unreachable | computed | 1/3 | 1/3 |
| `java-r-halo` | `org.springframework.security:spring-security-crypto@7.2.0` `org/springframework/security/crypto/encrypt/RsaKeyHelper.java:156` | RSA | unreachable | computed | 2/3 | 2/3 |
| `java-r-halo` | `org.springframework.security:spring-security-crypto@7.2.0` `org/springframework/security/crypto/encrypt/RsaKeyHelper.java:249` | RSA | unreachable | computed | 1/3 | 1/3 |
| `java-r-halo` | `org.springframework.security:spring-security-crypto@7.2.0` `org/springframework/security/crypto/password/LdapShaPasswordEncoder.java:113` | SHA | unreachable | annotators | 0/3 | 0/3 |
| `java-r-halo` | `org.springframework.security:spring-security-web@7.2.0` `org/springframework/security/web/authentication/password/HaveIBeenPwnedRestApiPasswordChecker.java:107` | SHA-1 | unreachable | computed | 2/3 | 2/3 |
| `java-r-halo` | `org.springframework.security:spring-security-web@7.2.0` `org/springframework/security/web/authentication/password/HaveIBeenPwnedRestApiReactivePasswordChecker.java:102` | SHA-1 | unreachable | computed | 2/3 | 2/3 |
| `java-r-halo` | `org.springframework.security:spring-security-web@7.2.0` `org/springframework/security/web/authentication/www/DigestAuthUtils.java:183` | MD5 | unreachable | annotators | 2/3 | 2/3 |
| `python-r-moneyprinterturbo` | `ImageIO@2.37.3` `imageio/plugins/_bsdf.py:644` | MD5 | unreachable | annotators | 3/3 | 3/3 |
| `python-r-moneyprinterturbo` | `ImageIO@2.37.3` `imageio/plugins/_bsdf.py:770` | MD5 | unreachable | computed | 3/3 | 3/3 |
| `python-r-moneyprinterturbo` | `Jinja2@3.1.6` `jinja2/bccache.py:156` | SHA-1 | unreachable | annotators | 3/3 | 3/3 |
| `python-r-moneyprinterturbo` | `Jinja2@3.1.6` `jinja2/loaders.py:661` | SHA-1 | unreachable | annotators | 3/3 | 3/3 |
| `python-r-moneyprinterturbo` | `PyJWT@2.15.1` `jwt/algorithms.py:666` | RSA | reachable | annotators | 3/3 | 0/3 |
| `python-r-moneyprinterturbo` | `PyJWT@2.15.1` `jwt/algorithms.py:777` | EC | unreachable | annotators | 3/3 | 3/3 |
| `python-r-moneyprinterturbo` | `PyJWT@2.15.1` `jwt/algorithms.py:874` | EC | unreachable | annotators | 0/3 | 0/3 |
| `python-r-moneyprinterturbo` | `aiohttp@3.14.5` `aiohttp/client.py:1357` | SHA-1 | unreachable | computed | 1/3 | 1/3 |
| `python-r-moneyprinterturbo` | `aiohttp@3.14.5` `aiohttp/client_middleware_digest_auth.py:332` | SHA-1 | unreachable | annotators | 3/3 | 3/3 |
| `python-r-moneyprinterturbo` | `aiohttp@3.14.5` `aiohttp/web_ws.py:338` | SHA-1 | unreachable | annotators | 3/3 | 3/3 |
| `python-r-moneyprinterturbo` | `botocore@1.43.121` `botocore/compat.py:146` | MD5 | reachable | computed | 0/3 | 0/3 |
| `python-r-moneyprinterturbo` | `botocore@1.43.121` `botocore/credentials.py:858` | SHA-1 | reachable | annotators | 0/3 | 0/3 |
| `python-r-moneyprinterturbo` | `botocore@1.43.121` `botocore/utils.py:3406` | SHA-1 | reachable | annotators | 0/3 | 0/3 |
| `python-r-moneyprinterturbo` | `google-auth@2.55.2` `google/auth/crypt/_python_rsa.py:193` | RSA | unreachable | annotators | 0/3 | 0/3 |
| `python-r-moneyprinterturbo` | `litellm@1.103.1` `litellm/integrations/s3_v2.py:529` | MD5 | unreachable | computed | 3/3 | 3/3 |
| `python-r-moneyprinterturbo` | `litellm@1.103.1` `litellm/litellm_core_utils/get_model_cost_map.py:58` | SHA-1 | reachable | computed | 3/3 | 3/3 |
| `python-r-moneyprinterturbo` | `protobuf@5.29.6` `google/protobuf/proto_builder.py:68` | SHA-1 | unreachable | computed | 3/3 | 3/3 |
| `python-r-moneyprinterturbo` | `redis@5.2.0` `redis/ocsp.py:136` | SHA-1 | unreachable | annotators | 1/3 | 1/3 |
| `python-r-moneyprinterturbo` | `requests@2.33.1` `requests/auth.py:148` | MD5 | unreachable | annotators | 3/3 | 3/3 |
| `python-r-moneyprinterturbo` | `requests@2.33.1` `requests/auth.py:156` | SHA-1 | unreachable | annotators | 3/3 | 3/3 |
| `python-r-strix` | `PyJWT@2.13.0` `jwt/algorithms.py:582` | RSA | unreachable | annotators | 2/3 | 0/3 |
| `python-r-strix` | `aiohttp@3.14.5` `aiohttp/client.py:1357` | SHA-1 | unreachable | computed | 3/3 | 3/3 |
| `python-r-strix` | `aiohttp@3.14.5` `aiohttp/web_ws.py:338` | SHA-1 | unreachable | annotators | 3/3 | 3/3 |
| `python-r-strix` | `botocore@1.44.19` `botocore/httpchecksum.py:169` | SHA-1 | unreachable | annotators | 2/3 | 2/3 |
| `python-r-strix` | `botocore@1.44.19` `botocore/utils.py:3420` | SHA-1 | reachable | annotators | 0/3 | 0/3 |
| `python-r-strix` | `fsspec@2026.6.0` `fsspec/utils.py:316` | MD5 | unreachable | annotators | 3/3 | 3/3 |
| `python-r-strix` | `google-auth@2.55.1` `google/auth/crypt/_python_rsa.py:118` | RSA | unreachable | annotators | 0/3 | 0/3 |
| `python-r-strix` | `google-auth@2.55.1` `google/auth/crypt/_python_rsa.py:186` | RSA | unreachable | annotators | 0/3 | 0/3 |
| `python-r-strix` | `huggingface_hub@1.21.0` `huggingface_hub/_local_folder.py:473` | SHA-1 | unreachable | computed | 3/3 | 3/3 |
| `python-r-strix` | `litellm@1.112.2` `litellm/litellm_core_utils/get_model_cost_map.py:509` | SHA-1 | unreachable | computed | 3/3 | 3/3 |
| `python-r-strix` | `openai-agents@0.19.0` `agents/mcp/util.py:427` | SHA-1 | unreachable | annotators | 1/3 | 1/3 |
| `python-r-strix` | `pypdf@6.14.2` `pypdf/_encryption.py:349` | MD5 | unreachable | annotators | 3/3 | 3/3 |
| `python-r-strix` | `pypdf@6.14.2` `pypdf/_writer.py:144` | MD5 | reachable | annotators | 3/3 | 3/3 |
| `python-r-strix` | `reportlab@5.0.0` `reportlab/lib/pdfencrypt.py:379` | MD5 | unreachable | annotators | 2/3 | 2/3 |
| `python-r-strix` | `reportlab@5.0.0` `reportlab/pdfgen/canvas.py:1135` | MD5 | unreachable | computed | 3/3 | 3/3 |
| `python-r-strix` | `reportlab@5.0.0` `reportlab/pdfgen/canvas.py:1137` | MD5 | unreachable | computed | 3/3 | 3/3 |
| `python-r-strix` | `requests@2.34.2` `requests/auth.py:237` | SHA-1 | unreachable | annotators | 3/3 | 3/3 |
| `python-r-strix` | `websockets@15.0.1` `websockets/utils.py:32` | SHA-1 | unreachable | annotators | 3/3 | 3/3 |

## Exact answers by inventory coverage

Each cell counts answers with the exact site and correct verdict over all opportunities in that group. Sites are counted once, opportunities once per repetition. Arm A never saw the inventory. This breakdown does not tell us which findings an agent read.

| Inventory evidence | Sites | C |
|---|---:|---:|
| No exact match | 161 | 0.238 (115/483) |
| Exact, wrong or unknown verdict | 58 | 0.580 (101/174) |
| Exact, correct verdict | 48 | 0.910 (131/144) |
