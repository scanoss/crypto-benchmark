# Suite E real dependencies: coverage

Written by `cbench real-score`. Recalls are pooled over the runs.

## Recall

All labels.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 6 | 0.678 (124/183) | 0.585 (107/183) | 0.672 (123/183) | 0.585 (107/183) |

Computed labels alone.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 6 | 0.604 (67/111) | 0.532 (59/111) | 0.595 (66/111) | 0.532 (59/111) |

Uses the application reaches.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 6 | 0.444 (24/54) | 0.444 (24/54) | 0.444 (24/54) | 0.444 (24/54) |

Uses it never reaches.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 6 | 0.775 (100/129) | 0.643 (83/129) | 0.767 (99/129) | 0.643 (83/129) |

## Recall by language

go.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 6 | 0.678 (124/183) | 0.585 (107/183) | 0.672 (123/183) | 0.585 (107/183) |

## Recall by entry

`go-r-memos`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 3 | 0.760 (57/75) | 0.680 (51/75) | 0.760 (57/75) | 0.680 (51/75) |

`go-r-rclone`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| C code and coverage-aware inventory (C+) | 3 | 0.620 (67/108) | 0.519 (56/108) | 0.611 (66/108) | 0.519 (56/108) |

## Claims

Precision counts a claim as right when its lines call a cryptographic package. The next column asks only for a file that does.

| Arm | Claims | Precision, exact line | Precision, file | No such file | Ignored | Runs without a claims block |
|---|---|---|---|---|---|---|
| C | 685 | 0.682 (467/685) | 0.866 (593/685) | 72 | 343 | 0 |

## Per-run distributions

Median [minimum, maximum]. Precision excludes runs without in-scope claims.

| Arm | Named recall | Exact recall | Claim precision | Runs with precision |
|---|---|---|---|---|
| C | 0.699 [0.611, 0.760] | 0.686 [0.611, 0.760] | 0.711 [0.608, 0.829] | 6/6 |

## Where matches stop

Each expected site in each run is counted once. The last column is a complete match. A missing verdict counts as incorrect.

| Arm | No named match | Named only, lines missed | Exact, verdict missed | Exact, right verdict |
|---|---|---|---|---|
| C | 59 | 1 | 16 | 107 |

## Cost, time and tool calls

Median and range per run. The scan is not included.

| Arm | USD | Seconds | Tool calls | Not ok |
|---|---|---|---|---|
| C | 0.782 [0.357, 1.211] | 185.0 [111.8, 309.4] | 24 [19, 32] | 0 |

## Items

Times each item was named and given at its exact line, both with the right verdict, by arm.

| Entry | Use | Algorithm | Label | From | C named | C exact |
|---|---|---|---|---|---|---|
| `go-r-memos` | `cloud.google.com/go/auth@v0.23.1` `internal/jwt/jwt.go:195` | RSA | unreachable | computed | 3/3 | 3/3 |
| `go-r-memos` | `cloud.google.com/go/auth@v0.23.1` `internal/jwt/jwt.go:202` | ECDSA | unreachable | computed | 3/3 | 3/3 |
| `go-r-memos` | `github.com/aws/aws-sdk-go-v2/credentials@v1.21.4` `logincreds/dpop.go:65` | ECDSA | unreachable | annotators | 0/3 | 0/3 |
| `go-r-memos` | `github.com/aws/aws-sdk-go-v2/credentials@v1.21.4` `ssocreds/sso_cached_token.go:32` | SHA-1 | unreachable | annotators | 0/3 | 0/3 |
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
| `go-r-rclone` | `cloud.google.com/go/auth@v0.24.1-0.20261001053825-dbc26066f70a` `internal/jwt/jwt.go:195` | RSA | unreachable | computed | 3/3 | 3/3 |
| `go-r-rclone` | `cloud.google.com/go/auth@v0.24.1-0.20261001053825-dbc26066f70a` `internal/jwt/jwt.go:202` | ECDSA | unreachable | computed | 3/3 | 3/3 |
| `go-r-rclone` | `github.com/FilenCloudDienste/filen-sdk-go@v0.0.42` `filen/crypto/crypto.go:525` | RSA | unreachable | annotators | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/FilenCloudDienste/filen-sdk-go@v0.0.42` `filen/crypto/crypto.go:551` | SHA-1 | reachable | annotators | 3/3 | 3/3 |
| `go-r-rclone` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/curve_info.go:26` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/curve_info.go:32` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/curve_info.go:38` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/generic.go:90` | EC | reachable | annotators | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/generic.go:98` | EC | reachable | annotators | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/key_generation.go:441` | RSA | unreachable | annotators | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/ProtonMail/go-srp@v0.0.7` `challenge.go:59` | X25519 | unreachable | computed | 3/3 | 3/3 |
| `go-r-rclone` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.6` `internal/crypto/ecc.go:29` | EC | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.6` `internal/crypto/ecc.go:49` | EC | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.6` `internal/crypto/ecc.go:70` | ECDSA | unreachable | computed | 3/3 | 3/3 |
| `go-r-rclone` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.6` `v4a.go:60` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.6` `v4a.go:62` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/aws/aws-sdk-go-v2/service/internal/checksum@v1.11.7` `algorithms.go:165` | MD5 | unreachable | computed | 3/3 | 3/3 |
| `go-r-rclone` | `github.com/colinmarc/hdfs/v2@v2.4.0` `internal/transfer/digest_md5.go:158` | MD5 | reachable | annotators | 3/3 | 3/3 |
| `go-r-rclone` | `github.com/colinmarc/hdfs/v2@v2.4.0` `internal/transfer/digest_md5.go:171` | MD5 | reachable | annotators | 3/3 | 3/3 |
| `go-r-rclone` | `github.com/golang-jwt/jwt/v5@v5.3.1` `rsa.go:65` | RSA | unreachable | annotators | 3/3 | 3/3 |
| `go-r-rclone` | `github.com/golang-jwt/jwt/v5@v5.3.1` `rsa_pss.go:103` | RSA | unreachable | annotators | 3/3 | 3/3 |
| `go-r-rclone` | `github.com/google/uuid@v1.6.0` `hash.go:50` | MD5 | unreachable | computed | 3/3 | 3/3 |
| `go-r-rclone` | `github.com/google/uuid@v1.6.0` `hash.go:58` | SHA-1 | unreachable | computed | 3/3 | 3/3 |
| `go-r-rclone` | `github.com/ncw/swift/v2@v2.0.5` `swift.go:1566` | MD5 | unreachable | annotators | 3/3 | 3/3 |
| `go-r-rclone` | `github.com/oracle/oci-go-sdk/v65@v65.127.0` `common/auth/federation_client.go:763` | RSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/oracle/oci-go-sdk/v65@v65.127.0` `common/auth/federation_client.go:768` | RSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/oracle/oci-go-sdk/v65@v65.127.0` `common/auth/federation_client.go:961` | RSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/oracle/oci-go-sdk/v65@v65.127.0` `common/auth/utils.go:109` | RSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/oracle/oci-go-sdk/v65@v65.127.0` `common/auth/workload_identity_federation.go:173` | RSA | unreachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `github.com/oracle/oci-go-sdk/v65@v65.127.0` `common/auth/workload_identity_federation.go:178` | MD5 | unreachable | computed | 3/3 | 3/3 |
| `go-r-rclone` | `github.com/rclone/gofakes3@v0.0.12` `sse.go:49` | MD5 | reachable | annotators | 3/3 | 3/3 |
| `go-r-rclone` | `golang.org/x/oauth2@v0.37.0` `jws/jws.go:179` | RSA | unreachable | computed | 3/3 | 3/3 |
| `go-r-rclone` | `storj.io/common@v0.0.0-20260818140313-d38275a3768b` `pkcrypto/signing.go:33` | EC | reachable | computed | 0/3 | 0/3 |
| `go-r-rclone` | `storj.io/common@v0.0.0-20260818140313-d38275a3768b` `pkcrypto/signing.go:54` | RSA | unreachable | computed | 3/3 | 3/3 |
| `go-r-rclone` | `storj.io/common@v0.0.0-20260818140313-d38275a3768b` `pkcrypto/signing.go:93` | RSA | reachable | annotators | 3/3 | 3/3 |
| `go-r-rclone` | `storj.io/common@v0.0.0-20260818140313-d38275a3768b` `storj/piecekey.go:30` | Ed25519 | unreachable | computed | 2/3 | 2/3 |

## Exact answers by inventory coverage

Each cell counts answers with the exact site and correct verdict over all opportunities in that group. Sites are counted once, opportunities once per repetition. Arm A never saw the inventory. This breakdown does not tell us which findings an agent read.

| Inventory evidence | Sites | C |
|---|---:|---:|
| No exact match | 21 | 0.048 (3/63) |
| Exact, wrong or unknown verdict | 9 | 0.556 (15/27) |
| Exact, correct verdict | 31 | 0.957 (89/93) |
