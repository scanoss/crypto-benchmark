# Suite E real dependencies: 2026-12-22-claude-sonnet-5-5-container

Written by `cbench real-score`. Recalls are pooled over the runs.

## Recall

All labels.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 45 | 0.619 (826/1335) | 0.506 (675/1335) | 0.605 (808/1335) | 0.493 (658/1335) |
| B inventory only | 45 | 0.259 (346/1335) | 0.210 (281/1335) | 0.253 (338/1335) | 0.209 (279/1335) |
| C inventory and code | 45 | 0.490 (654/1335) | 0.371 (495/1335) | 0.479 (639/1335) | 0.363 (485/1335) |

Computed labels alone.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 45 | 0.527 (416/790) | 0.453 (358/790) | 0.522 (412/790) | 0.448 (354/790) |
| B inventory only | 45 | 0.235 (186/790) | 0.219 (173/790) | 0.234 (185/790) | 0.218 (172/790) |
| C inventory and code | 45 | 0.418 (330/790) | 0.330 (261/790) | 0.415 (328/790) | 0.328 (259/790) |

Uses the application reaches.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 45 | 0.582 (189/325) | 0.468 (152/325) | 0.557 (181/325) | 0.443 (144/325) |
| B inventory only | 45 | 0.234 (76/325) | 0.095 (31/325) | 0.228 (74/325) | 0.095 (31/325) |
| C inventory and code | 45 | 0.455 (148/325) | 0.323 (105/325) | 0.437 (142/325) | 0.305 (99/325) |

Uses it never reaches.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 45 | 0.631 (637/1010) | 0.518 (523/1010) | 0.621 (627/1010) | 0.509 (514/1010) |
| B inventory only | 45 | 0.267 (270/1010) | 0.248 (250/1010) | 0.261 (264/1010) | 0.246 (248/1010) |
| C inventory and code | 45 | 0.501 (506/1010) | 0.386 (390/1010) | 0.492 (497/1010) | 0.382 (386/1010) |

## Recall by language

go.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 25 | 0.616 (490/795) | 0.496 (394/795) | 0.609 (484/795) | 0.489 (389/795) |
| B inventory only | 25 | 0.281 (223/795) | 0.234 (186/795) | 0.281 (223/795) | 0.234 (186/795) |
| C inventory and code | 25 | 0.550 (437/795) | 0.408 (324/795) | 0.548 (436/795) | 0.406 (323/795) |

java.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 10 | 0.549 (192/350) | 0.457 (160/350) | 0.549 (192/350) | 0.457 (160/350) |
| B inventory only | 10 | 0.046 (16/350) | 0.034 (12/350) | 0.031 (11/350) | 0.031 (11/350) |
| C inventory and code | 10 | 0.209 (73/350) | 0.160 (56/350) | 0.191 (67/350) | 0.157 (55/350) |

python.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 10 | 0.758 (144/190) | 0.637 (121/190) | 0.695 (132/190) | 0.574 (109/190) |
| B inventory only | 10 | 0.563 (107/190) | 0.437 (83/190) | 0.547 (104/190) | 0.432 (82/190) |
| C inventory and code | 10 | 0.758 (144/190) | 0.605 (115/190) | 0.716 (136/190) | 0.563 (107/190) |

## Recall by entry

`go-r-gitea`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 5 | 0.464 (116/250) | 0.384 (96/250) | 0.452 (113/250) | 0.376 (94/250) |
| B inventory only | 5 | 0.316 (79/250) | 0.252 (63/250) | 0.316 (79/250) | 0.252 (63/250) |
| C inventory and code | 5 | 0.428 (107/250) | 0.344 (86/250) | 0.428 (107/250) | 0.344 (86/250) |

`go-r-memos`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 5 | 0.760 (95/125) | 0.672 (84/125) | 0.760 (95/125) | 0.672 (84/125) |
| B inventory only | 5 | 0.000 (0/125) | 0.000 (0/125) | 0.000 (0/125) | 0.000 (0/125) |
| C inventory and code | 5 | 0.752 (94/125) | 0.616 (77/125) | 0.744 (93/125) | 0.608 (76/125) |

`go-r-open-code-review`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 5 | 0.691 (38/55) | 0.655 (36/55) | 0.673 (37/55) | 0.636 (35/55) |
| B inventory only | 5 | 0.564 (31/55) | 0.400 (22/55) | 0.564 (31/55) | 0.400 (22/55) |
| C inventory and code | 5 | 0.636 (35/55) | 0.582 (32/55) | 0.636 (35/55) | 0.582 (32/55) |

`go-r-prometheus`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 5 | 0.703 (130/185) | 0.670 (124/185) | 0.692 (128/185) | 0.659 (122/185) |
| B inventory only | 5 | 0.611 (113/185) | 0.546 (101/185) | 0.611 (113/185) | 0.546 (101/185) |
| C inventory and code | 5 | 0.622 (115/185) | 0.584 (108/185) | 0.622 (115/185) | 0.584 (108/185) |

`go-r-rclone`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 5 | 0.617 (111/180) | 0.300 (54/180) | 0.617 (111/180) | 0.300 (54/180) |
| B inventory only | 5 | 0.000 (0/180) | 0.000 (0/180) | 0.000 (0/180) | 0.000 (0/180) |
| C inventory and code | 5 | 0.478 (86/180) | 0.117 (21/180) | 0.478 (86/180) | 0.117 (21/180) |

`java-r-conductor`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 5 | 0.656 (128/195) | 0.564 (110/195) | 0.656 (128/195) | 0.564 (110/195) |
| B inventory only | 5 | 0.000 (0/195) | 0.000 (0/195) | 0.000 (0/195) | 0.000 (0/195) |
| C inventory and code | 5 | 0.251 (49/195) | 0.210 (41/195) | 0.251 (49/195) | 0.210 (41/195) |

`java-r-halo`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 5 | 0.413 (64/155) | 0.323 (50/155) | 0.413 (64/155) | 0.323 (50/155) |
| B inventory only | 5 | 0.103 (16/155) | 0.077 (12/155) | 0.071 (11/155) | 0.071 (11/155) |
| C inventory and code | 5 | 0.155 (24/155) | 0.097 (15/155) | 0.116 (18/155) | 0.090 (14/155) |

`python-r-moneyprinterturbo`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 5 | 0.770 (77/100) | 0.650 (65/100) | 0.710 (71/100) | 0.590 (59/100) |
| B inventory only | 5 | 0.630 (63/100) | 0.550 (55/100) | 0.610 (61/100) | 0.550 (55/100) |
| C inventory and code | 5 | 0.820 (82/100) | 0.690 (69/100) | 0.770 (77/100) | 0.640 (64/100) |

`python-r-strix`.

| Arm | Runs | Named | Named, right verdict | Exact | Exact, right verdict |
|---|---|---|---|---|---|
| A no inventory | 5 | 0.744 (67/90) | 0.622 (56/90) | 0.678 (61/90) | 0.556 (50/90) |
| B inventory only | 5 | 0.489 (44/90) | 0.311 (28/90) | 0.478 (43/90) | 0.300 (27/90) |
| C inventory and code | 5 | 0.689 (62/90) | 0.511 (46/90) | 0.656 (59/90) | 0.478 (43/90) |

## Claims

Precision counts a claim as right when its lines call a cryptographic package. The next column asks only for a file that does.

| Arm | Claims | Precision, exact line | Precision, file | No such file | Ignored | Runs without a claims block |
|---|---|---|---|---|---|---|
| A | 2850 | 0.891 (2539/2850) | 0.980 (2793/2850) | 0 | 662 | 0 |
| B | 1311 | 0.703 (922/1311) | 0.805 (1056/1311) | 237 | 1257 | 0 |
| C | 2466 | 0.815 (2010/2466) | 0.903 (2227/2466) | 210 | 1704 | 1 |

## Per-run distributions

Median [minimum, maximum]. Precision excludes runs without in-scope claims.

| Arm | Named recall | Exact recall | Claim precision | Runs with precision |
|---|---|---|---|---|
| A | 0.667 [0.194, 0.900] | 0.649 [0.194, 0.838] | 0.947 [0.714, 1.000] | 45/45 |
| B | 0.280 [0.000, 0.900] | 0.280 [0.000, 0.850] | 0.721 [0.000, 1.000] | 40/45 |
| C | 0.611 [0.000, 0.900] | 0.611 [0.000, 0.850] | 0.946 [0.540, 1.000] | 44/45 |

## Where matches stop

Each expected site in each run is counted once. The last column is a complete match. A missing verdict counts as incorrect.

| Arm | No named match | Named only, lines missed | Exact, verdict missed | Exact, right verdict |
|---|---|---|---|---|
| A | 509 | 18 | 150 | 658 |
| B | 989 | 8 | 59 | 279 |
| C | 681 | 15 | 154 | 485 |

## Differences from code only

Percentage points for pooled recall and precision, differences of medians for resource use. Time excludes the scan.

| Arms | Named | Named, right verdict | Exact | Exact, right verdict | Precision | USD | Seconds | Tool calls |
|---|---|---|---|---|---|---|---|---|
| B−A | -36.0 | -29.5 | -35.2 | -28.4 | -18.8 | -0.166 | -99.0 | -8.0 |
| C−A | -12.9 | -13.5 | -12.7 | -13.0 | -7.6 | -0.035 | -56.9 | -4.0 |

## Cost, time and tool calls

Median and range per run. The scan is not included.

| Arm | USD | Seconds | Tool calls | Not ok |
|---|---|---|---|---|
| A | 0.425 [0.211, 1.651] | 136.1 [53.7, 504.3] | 16 [9, 43] | 0 |
| B | 0.259 [0.003, 0.850] | 37.1 [4.0, 179.6] | 8 [1, 17] | 0 |
| C | 0.390 [0.107, 1.318] | 79.2 [34.0, 340.7] | 12 [6, 26] | 0 |

## Items

Times each item was named and given at its exact line, both with the right verdict, by arm.

| Entry | Use | Algorithm | Label | From | A named | A exact | B named | B exact | C named | C exact |
|---|---|---|---|---|---|---|---|---|---|---|
| `go-r-gitea` | `github.com/ProtonMail/go-crypto@v1.5.2` `brainpool/rcurve.go:73` | EC | unreachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/curve_info.go:26` | EC | reachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/curve_info.go:32` | EC | reachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/curve_info.go:38` | EC | reachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/generic.go:93` | EC | unreachable | annotators | 3/5 | 3/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/generic.go:130` | ECDSA | reachable | annotators | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-gitea` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/packet/encrypted_key.go:471` | RSA | unreachable | computed | 4/5 | 4/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-gitea` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/packet/private_key.go:981` | RSA | reachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/packet/public_key.go:1050` | DSA | reachable | annotators | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-gitea` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/packet/symmetrically_encrypted_mdc.go:251` | SHA-1 | unreachable | computed | 4/5 | 4/5 | 5/5 | 5/5 | 4/5 | 4/5 |
| `go-r-gitea` | `github.com/caddyserver/certmagic@v0.25.6` `account.go:105` | ECDSA | reachable | annotators | 4/5 | 4/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-gitea` | `github.com/caddyserver/certmagic@v0.25.6` `crypto.go:379` | ECDSA | unreachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/go-sql-driver/mysql@v1.11.0` `auth_parsec.go:74` | Ed25519 | reachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 2/5 | 2/5 |
| `go-r-gitea` | `github.com/go-sql-driver/mysql@v1.11.0` `auth_sha256.go:144` | RSA | reachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 2/5 | 2/5 |
| `go-r-gitea` | `github.com/go-webauthn/webauthn@v0.18.2` `protocol/webauthncose/webauthncose.go:250` | ECDH | unreachable | annotators | 0/5 | 0/5 | 1/5 | 1/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/go-webauthn/webauthn@v0.18.2` `protocol/webauthncose/webauthncose.go:256` | ECDH | unreachable | annotators | 1/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/go-webauthn/webauthn@v0.18.2` `protocol/webauthncose/webauthncose.go:378` | EC | reachable | annotators | 1/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/golang-jwt/jwt/v5@v5.4.0` `rsa_pss.go:127` | RSA | unreachable | annotators | 0/5 | 0/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `legacy/tpm2/constants.go:436` | EC | reachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `legacy/tpm2/constants.go:437` | EC | reachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `legacy/tpm2/constants.go:438` | EC | reachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `legacy/tpm2/constants.go:439` | EC | reachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/crypto.go:46` | RSA | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/crypto.go:139` | EC | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/crypto.go:141` | EC | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/crypto.go:143` | EC | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/crypto.go:165` | ECDSA | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/crypto.go:170` | ECDH | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/crypto.go:171` | ECDH | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/crypto.go:181` | ECDH | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/crypto.go:184` | ECDH | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/crypto.go:187` | ECDH | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/labeled_kem_ecc.go:52` | ECDH | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/labeled_kem_ecc.go:62` | ECDH | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/labeled_kem_ecc.go:62` | ECDH | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/labeled_kem_ecc.go:79` | ECDH | unreachable | computed | 0/5 | 0/5 | 1/5 | 1/5 | 4/5 | 4/5 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/labeled_kem_ecc.go:83` | ECDH | unreachable | computed | 0/5 | 0/5 | 1/5 | 1/5 | 4/5 | 4/5 |
| `go-r-gitea` | `github.com/google/go-tpm@v0.9.8` `tpm2/labeled_kem_rsa.go:97` | RSA | unreachable | computed | 2/5 | 2/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/google/uuid@v1.6.0` `hash.go:50` | MD5 | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-gitea` | `github.com/google/uuid@v1.6.0` `hash.go:58` | SHA-1 | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-gitea` | `github.com/miekg/dns@v1.1.73` `dnssec.go:455` | ECDSA | unreachable | annotators | 5/5 | 5/5 | 1/5 | 1/5 | 4/5 | 4/5 |
| `go-r-gitea` | `github.com/miekg/dns@v1.1.73` `dnssec_keygen.go:68` | Ed25519 | unreachable | annotators | 5/5 | 5/5 | 1/5 | 1/5 | 4/5 | 4/5 |
| `go-r-gitea` | `github.com/minio/md5-simd@v1.1.2` `md5.go:42` | MD5 | reachable | computed | 3/5 | 3/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/minio/minio-go/v7@v7.4.1` `utils.go:646` | MD5 | reachable | computed | 5/5 | 5/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-gitea` | `github.com/mrjones/oauth@v0.0.0-20190623134757-126b35219450` `oauth.go:1160` | RSA | unreachable | computed | 5/5 | 5/5 | 1/5 | 1/5 | 4/5 | 4/5 |
| `go-r-gitea` | `github.com/mrjones/oauth@v0.0.0-20190623134757-126b35219450` `oauth.go:1188` | RSA | unreachable | computed | 5/5 | 5/5 | 1/5 | 1/5 | 4/5 | 4/5 |
| `go-r-gitea` | `github.com/redis/go-redis/v9@v9.24.1` `script.go:47` | SHA-1 | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-gitea` | `golang.org/x/oauth2@v0.38.0` `jws/jws.go:160` | RSA | unreachable | computed | 5/5 | 5/5 | 1/5 | 1/5 | 4/5 | 4/5 |
| `go-r-gitea` | `golang.org/x/oauth2@v0.38.0` `jws/jws.go:179` | RSA | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-gitea` | `xorm.io/xorm@v1.4.3` `caches/encode.go:18` | MD5 | unreachable | computed | 4/5 | 4/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-memos` | `cloud.google.com/go/auth@v0.23.1` `internal/jwt/jwt.go:195` | RSA | unreachable | computed | 5/5 | 5/5 | 0/5 | 0/5 | 5/5 | 5/5 |
| `go-r-memos` | `cloud.google.com/go/auth@v0.23.1` `internal/jwt/jwt.go:202` | ECDSA | unreachable | computed | 5/5 | 5/5 | 0/5 | 0/5 | 4/5 | 4/5 |
| `go-r-memos` | `github.com/aws/aws-sdk-go-v2/credentials@v1.21.4` `logincreds/dpop.go:65` | ECDSA | unreachable | annotators | 2/5 | 2/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-memos` | `github.com/aws/aws-sdk-go-v2/credentials@v1.21.4` `ssocreds/sso_cached_token.go:32` | SHA-1 | unreachable | annotators | 2/5 | 2/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-memos` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13` `internal/crypto/ecc.go:29` | EC | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-memos` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13` `internal/crypto/ecc.go:49` | EC | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-memos` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13` `internal/crypto/ecc.go:70` | ECDSA | unreachable | computed | 5/5 | 5/5 | 0/5 | 0/5 | 4/5 | 4/5 |
| `go-r-memos` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13` `v4a.go:60` | EC | reachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 1/5 | 0/5 |
| `go-r-memos` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13` `v4a.go:62` | EC | reachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-memos` | `github.com/aws/aws-sdk-go-v2/service/internal/checksum@v1.11.14` `algorithms.go:165` | MD5 | unreachable | computed | 5/5 | 5/5 | 0/5 | 0/5 | 4/5 | 4/5 |
| `go-r-memos` | `github.com/aws/smithy-go@v1.28.10` `transport/http/md5_checksum.go:13` | MD5 | unreachable | computed | 5/5 | 5/5 | 0/5 | 0/5 | 4/5 | 4/5 |
| `go-r-memos` | `github.com/coder/websocket@v1.8.15` `accept.go:373` | SHA-1 | unreachable | computed | 5/5 | 5/5 | 0/5 | 0/5 | 5/5 | 5/5 |
| `go-r-memos` | `github.com/go-sql-driver/mysql@v1.10.2` `auth.go:228` | RSA | reachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 5/5 | 5/5 |
| `go-r-memos` | `github.com/golang-jwt/jwt/v5@v5.3.1` `ecdsa.go:83` | ECDSA | unreachable | annotators | 4/5 | 4/5 | 0/5 | 0/5 | 4/5 | 4/5 |
| `go-r-memos` | `github.com/golang-jwt/jwt/v5@v5.3.1` `ed25519.go:49` | Ed25519 | unreachable | annotators | 4/5 | 4/5 | 0/5 | 0/5 | 4/5 | 4/5 |
| `go-r-memos` | `github.com/golang-jwt/jwt/v5@v5.3.1` `rsa.go:88` | RSA | unreachable | annotators | 4/5 | 4/5 | 0/5 | 0/5 | 4/5 | 4/5 |
| `go-r-memos` | `github.com/golang-jwt/jwt/v5@v5.3.1` `rsa_pss.go:103` | RSA | unreachable | annotators | 4/5 | 4/5 | 0/5 | 0/5 | 4/5 | 4/5 |
| `go-r-memos` | `github.com/golang-jwt/jwt/v5@v5.3.1` `rsa_pss.go:127` | RSA | unreachable | annotators | 4/5 | 4/5 | 0/5 | 0/5 | 4/5 | 4/5 |
| `go-r-memos` | `github.com/google/uuid@v1.6.0` `hash.go:50` | MD5 | unreachable | computed | 5/5 | 5/5 | 0/5 | 0/5 | 5/5 | 5/5 |
| `go-r-memos` | `github.com/google/uuid@v1.6.0` `hash.go:58` | SHA-1 | unreachable | computed | 5/5 | 5/5 | 0/5 | 0/5 | 5/5 | 5/5 |
| `go-r-memos` | `github.com/googleapis/enterprise-certificate-proxy@v0.3.21` `client/client.go:210` | RSA | unreachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-memos` | `github.com/googleapis/enterprise-certificate-proxy@v0.3.21` `client/client.go:211` | RSA | unreachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-memos` | `github.com/gorilla/websocket@v1.5.3` `util.go:20` | SHA-1 | unreachable | computed | 5/5 | 5/5 | 0/5 | 0/5 | 5/5 | 5/5 |
| `go-r-memos` | `github.com/lib/pq@v1.12.3` `conn.go:1482` | MD5 | reachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 5/5 | 5/5 |
| `go-r-memos` | `github.com/lithammer/shortuuid/v4@v4.3.0` `shortuuid.go:72` | SHA-1 | reachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 5/5 | 5/5 |
| `go-r-open-code-review` | `github.com/aws/aws-sdk-go-v2/credentials@v1.19.34` `logincreds/dpop.go:65` | ECDSA | reachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 3/5 | 3/5 |
| `go-r-open-code-review` | `github.com/aws/aws-sdk-go-v2/credentials@v1.19.34` `ssocreds/sso_cached_token.go:32` | SHA-1 | reachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 5/5 | 5/5 |
| `go-r-open-code-review` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.4.36` `internal/crypto/ecc.go:29` | EC | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-open-code-review` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.4.36` `internal/crypto/ecc.go:49` | EC | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-open-code-review` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.4.36` `internal/crypto/ecc.go:70` | ECDSA | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-open-code-review` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.4.36` `v4a.go:60` | EC | reachable | computed | 3/5 | 2/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-open-code-review` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.4.36` `v4a.go:62` | EC | reachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-open-code-review` | `github.com/aws/smithy-go@v1.27.6` `transport/http/md5_checksum.go:13` | MD5 | unreachable | computed | 5/5 | 5/5 | 2/5 | 2/5 | 5/5 | 5/5 |
| `go-r-open-code-review` | `github.com/google/uuid@v1.6.0` `hash.go:50` | MD5 | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-open-code-review` | `github.com/google/uuid@v1.6.0` `hash.go:58` | SHA-1 | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-open-code-review` | `github.com/pkoukk/tiktoken-go@v0.1.8` `load.go:53` | SHA-1 | unreachable | annotators | 3/5 | 3/5 | 5/5 | 5/5 | 4/5 | 4/5 |
| `go-r-prometheus` | `cloud.google.com/go/auth@v0.24.1-0.20261001053825-dbc26066f70a` `internal/jwt/jwt.go:195` | RSA | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-prometheus` | `cloud.google.com/go/auth@v0.24.1-0.20261001053825-dbc26066f70a` `internal/jwt/jwt.go:202` | ECDSA | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-prometheus` | `github.com/AzureAD/microsoft-authentication-library-for-go@v1.10.1` `apps/internal/oauth/ops/accesstokens/accesstokens.go:161` | SHA-1 | reachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 3/5 | 3/5 |
| `go-r-prometheus` | `github.com/AzureAD/microsoft-authentication-library-for-go@v1.10.1` `apps/managedidentity/servicefabric.go:120` | SHA-1 | reachable | annotators | 4/5 | 4/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-prometheus` | `github.com/aws/aws-sdk-go-v2/credentials@v1.21.4` `ssocreds/sso_cached_token.go:32` | SHA-1 | reachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 4/5 | 4/5 |
| `go-r-prometheus` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13` `internal/crypto/ecc.go:29` | EC | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-prometheus` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13` `internal/crypto/ecc.go:49` | EC | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-prometheus` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13` `internal/crypto/ecc.go:70` | ECDSA | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-prometheus` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13` `v4a.go:60` | EC | reachable | computed | 2/5 | 2/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-prometheus` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.13` `v4a.go:62` | EC | reachable | computed | 1/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-prometheus` | `github.com/aws/smithy-go@v1.28.10` `transport/http/md5_checksum.go:13` | MD5 | unreachable | computed | 5/5 | 5/5 | 4/5 | 4/5 | 4/5 | 4/5 |
| `go-r-prometheus` | `github.com/go-zookeeper/zk@v1.0.4` `util.go:29` | SHA-1 | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-prometheus` | `github.com/golang-jwt/jwt/v5@v5.3.1` `rsa.go:88` | RSA | reachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 3/5 | 3/5 |
| `go-r-prometheus` | `github.com/google/uuid@v1.6.0` `hash.go:50` | MD5 | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-prometheus` | `github.com/google/uuid@v1.6.0` `hash.go:58` | SHA-1 | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-prometheus` | `github.com/gophercloud/gophercloud/v2@v2.16.0` `openstack/compute/v2/servers/results.go:124` | RSA | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-prometheus` | `github.com/miekg/dns@v1.1.73` `dnssec.go:441` | RSA | unreachable | annotators | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-prometheus` | `github.com/miekg/dns@v1.1.73` `dnssec_keygen.go:57` | EC | unreachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-prometheus` | `github.com/miekg/dns@v1.1.73` `dnssec_keygen.go:59` | EC | unreachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-prometheus` | `github.com/miekg/dns@v1.1.73` `dnssec_keygen.go:61` | ECDSA | unreachable | annotators | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-prometheus` | `github.com/miekg/dns@v1.1.73` `sig0.go:178` | ECDSA | unreachable | annotators | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-prometheus` | `github.com/miekg/dns@v1.1.73` `sig0.go:186` | Ed25519 | unreachable | annotators | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-prometheus` | `github.com/oracle/oci-go-sdk/v65@v65.132.0` `common/auth/federation_client.go:644` | RSA | unreachable | computed | 1/5 | 1/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-prometheus` | `github.com/oracle/oci-go-sdk/v65@v65.132.0` `common/auth/federation_client.go:665` | RSA | unreachable | computed | 1/5 | 1/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-prometheus` | `github.com/oracle/oci-go-sdk/v65@v65.132.0` `common/auth/federation_client.go:707` | RSA | reachable | annotators | 1/5 | 1/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-prometheus` | `github.com/oracle/oci-go-sdk/v65@v65.132.0` `common/auth/federation_client.go:763` | RSA | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-prometheus` | `github.com/oracle/oci-go-sdk/v65@v65.132.0` `common/auth/federation_client.go:768` | RSA | unreachable | computed | 1/5 | 1/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-prometheus` | `github.com/oracle/oci-go-sdk/v65@v65.132.0` `common/auth/federation_client.go:961` | RSA | unreachable | computed | 5/5 | 5/5 | 4/5 | 4/5 | 3/5 | 3/5 |
| `go-r-prometheus` | `github.com/oracle/oci-go-sdk/v65@v65.132.0` `common/auth/utils.go:109` | RSA | unreachable | computed | 1/5 | 1/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-prometheus` | `github.com/oracle/oci-go-sdk/v65@v65.132.0` `common/auth/workload_identity_federation.go:173` | RSA | unreachable | computed | 1/5 | 1/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-prometheus` | `github.com/oracle/oci-go-sdk/v65@v65.132.0` `common/auth/workload_identity_federation.go:178` | MD5 | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-prometheus` | `github.com/oracle/oci-go-sdk/v65@v65.132.0` `common/http_signer.go:301` | RSA | unreachable | annotators | 0/5 | 0/5 | 4/5 | 4/5 | 1/5 | 1/5 |
| `go-r-prometheus` | `golang.org/x/oauth2@v0.38.0` `jws/jws.go:179` | RSA | unreachable | computed | 5/5 | 5/5 | 4/5 | 4/5 | 5/5 | 5/5 |
| `go-r-prometheus` | `k8s.io/client-go@v0.37.3` `util/cert/cert.go:173` | RSA | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-prometheus` | `k8s.io/client-go@v0.37.3` `util/cert/cert.go:206` | RSA | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-prometheus` | `k8s.io/client-go@v0.37.3` `util/keyutil/key.go:46` | ECDSA | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `go-r-prometheus` | `k8s.io/client-go@v0.37.3` `util/keyutil/key.go:46` | EC | unreachable | computed | 1/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `cloud.google.com/go/auth@v0.24.1-0.20261001053825-dbc26066f70a` `internal/jwt/jwt.go:195` | RSA | unreachable | computed | 2/5 | 2/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `cloud.google.com/go/auth@v0.24.1-0.20261001053825-dbc26066f70a` `internal/jwt/jwt.go:202` | ECDSA | unreachable | computed | 2/5 | 2/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/FilenCloudDienste/filen-sdk-go@v0.0.42` `filen/crypto/crypto.go:525` | RSA | unreachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/FilenCloudDienste/filen-sdk-go@v0.0.42` `filen/crypto/crypto.go:551` | SHA-1 | reachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 4/5 | 4/5 |
| `go-r-rclone` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/curve_info.go:26` | EC | reachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/curve_info.go:32` | EC | reachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/curve_info.go:38` | EC | reachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/generic.go:90` | EC | reachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/internal/ecc/generic.go:98` | EC | reachable | annotators | 1/5 | 1/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `go-r-rclone` | `github.com/ProtonMail/go-crypto@v1.5.2` `openpgp/key_generation.go:441` | RSA | unreachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/ProtonMail/go-srp@v0.0.7` `challenge.go:59` | X25519 | unreachable | computed | 2/5 | 2/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.6` `internal/crypto/ecc.go:29` | EC | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.6` `internal/crypto/ecc.go:49` | EC | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.6` `internal/crypto/ecc.go:70` | ECDSA | unreachable | computed | 4/5 | 4/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.6` `v4a.go:60` | EC | reachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/aws/aws-sdk-go-v2/internal/v4a@v1.5.6` `v4a.go:62` | EC | reachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/aws/aws-sdk-go-v2/service/internal/checksum@v1.11.7` `algorithms.go:165` | MD5 | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/colinmarc/hdfs/v2@v2.4.0` `internal/transfer/digest_md5.go:158` | MD5 | reachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 4/5 | 4/5 |
| `go-r-rclone` | `github.com/colinmarc/hdfs/v2@v2.4.0` `internal/transfer/digest_md5.go:171` | MD5 | reachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 4/5 | 4/5 |
| `go-r-rclone` | `github.com/golang-jwt/jwt/v5@v5.3.1` `rsa.go:65` | RSA | unreachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/golang-jwt/jwt/v5@v5.3.1` `rsa_pss.go:103` | RSA | unreachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/google/uuid@v1.6.0` `hash.go:50` | MD5 | unreachable | computed | 2/5 | 2/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/google/uuid@v1.6.0` `hash.go:58` | SHA-1 | unreachable | computed | 2/5 | 2/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/ncw/swift/v2@v2.0.5` `swift.go:1566` | MD5 | unreachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/oracle/oci-go-sdk/v65@v65.127.0` `common/auth/federation_client.go:763` | RSA | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/oracle/oci-go-sdk/v65@v65.127.0` `common/auth/federation_client.go:768` | RSA | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/oracle/oci-go-sdk/v65@v65.127.0` `common/auth/federation_client.go:961` | RSA | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/oracle/oci-go-sdk/v65@v65.127.0` `common/auth/utils.go:109` | RSA | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/oracle/oci-go-sdk/v65@v65.127.0` `common/auth/workload_identity_federation.go:173` | RSA | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/oracle/oci-go-sdk/v65@v65.127.0` `common/auth/workload_identity_federation.go:178` | MD5 | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `github.com/rclone/gofakes3@v0.0.12` `sse.go:49` | MD5 | reachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 4/5 | 4/5 |
| `go-r-rclone` | `golang.org/x/oauth2@v0.37.0` `jws/jws.go:179` | RSA | unreachable | computed | 3/5 | 3/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `storj.io/common@v0.0.0-20260818140313-d38275a3768b` `pkcrypto/signing.go:33` | EC | reachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `storj.io/common@v0.0.0-20260818140313-d38275a3768b` `pkcrypto/signing.go:54` | RSA | unreachable | computed | 1/5 | 1/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `go-r-rclone` | `storj.io/common@v0.0.0-20260818140313-d38275a3768b` `pkcrypto/signing.go:93` | RSA | reachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 4/5 | 4/5 |
| `go-r-rclone` | `storj.io/common@v0.0.0-20260818140313-d38275a3768b` `storj/piecekey.go:30` | Ed25519 | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-conductor` | `com.azure:azure-storage-common@12.24.1` `com/azure/storage/common/implementation/UploadUtils.java:165` | MD5 | unreachable | annotators | 1/5 | 1/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-conductor` | `com.datastax.cassandra:cassandra-driver-core@3.10.2` `com/datastax/driver/core/PagingState.java:88` | MD5 | unreachable | computed | 3/5 | 3/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-conductor` | `com.datastax.cassandra:cassandra-driver-core@3.10.2` `com/datastax/driver/core/Token.java:566` | MD5 | reachable | annotators | 4/5 | 4/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-conductor` | `com.google.auth:google-auth-library-oauth2-http@1.42.1` `com/google/auth/oauth2/TokenVerifier.java:399` | RSA | unreachable | computed | 5/5 | 5/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-conductor` | `com.google.auth:google-auth-library-oauth2-http@1.42.1` `com/google/auth/oauth2/TokenVerifier.java:411` | EC | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-conductor` | `com.google.auth:google-auth-library-oauth2-http@1.42.1` `com/google/auth/oauth2/TokenVerifier.java:415` | EC | unreachable | computed | 5/5 | 5/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-conductor` | `com.google.cloud:google-cloud-core@2.36.1` `com/google/cloud/testing/BaseEmulatorHelper.java:459` | MD5 | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-conductor` | `com.google.http-client:google-http-client@2.1.0` `com/google/api/client/util/SecurityUtils.java:124` | SHA1withRSA | unreachable | computed | 5/5 | 5/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-conductor` | `com.google.oauth-client:google-oauth-client@1.35.0` `com/google/api/client/auth/oauth/OAuthHmacSigner.java:60` | HmacSHA1 | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-conductor` | `com.google.oauth-client:google-oauth-client@1.35.0` `com/google/api/client/auth/openidconnect/IdTokenVerifier.java:675` | RSA | unreachable | computed | 4/5 | 4/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-conductor` | `com.google.oauth-client:google-oauth-client@1.35.0` `com/google/api/client/auth/openidconnect/IdTokenVerifier.java:687` | EC | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-conductor` | `com.google.oauth-client:google-oauth-client@1.35.0` `com/google/api/client/auth/openidconnect/IdTokenVerifier.java:691` | EC | unreachable | computed | 4/5 | 4/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-conductor` | `com.mysql:mysql-connector-j@9.7.0` `com/mysql/cj/protocol/ExportControlled.java:255` | RSA | reachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 2/5 | 2/5 |
| `java-r-conductor` | `com.mysql:mysql-connector-j@9.7.0` `com/mysql/cj/protocol/ExportControlled.java:319` | SHA256withRSA | reachable | annotators | 4/5 | 4/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-conductor` | `com.mysql:mysql-connector-j@9.7.0` `com/mysql/cj/sasl/ScramSha1SaslClient.java:81` | SHA-1 | reachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-conductor` | `com.rabbitmq:amqp-client@5.38.0` `com/rabbitmq/client/PemReader.java:219` | DSA | unreachable | annotators | 4/5 | 4/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-conductor` | `commons-io:commons-io@2.18.0` `org/apache/commons/io/input/MessageDigestCalculatingInputStream.java:197` | MD5 | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-conductor` | `io.nats:jnats@2.27.0` `io/nats/client/support/WebSocket.java:133` | SHA-1 | reachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-conductor` | `io.netty:netty-codec-http@4.2.17.Final` `io/netty/handler/codec/http/websocketx/WebSocketUtil.java:37` | MD5 | unreachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-conductor` | `org.apache.httpcomponents.client5:httpclient5@5.6.4` `org/apache/hc/client5/http/impl/auth/NTLMEngineImpl.java:1828` | MD5 | unreachable | computed | 4/5 | 4/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-conductor` | `org.apache.httpcomponents:httpclient@4.5.14` `org/apache/http/impl/auth/NTLMEngineImpl.java:1848` | MD5 | unreachable | annotators | 3/5 | 3/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-conductor` | `org.apache.kafka:kafka-clients@4.2.1` `org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java:82` | RSA | unreachable | computed | 3/5 | 3/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-conductor` | `org.apache.kafka:kafka-clients@4.2.1` `org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java:88` | SHA256withRSA | unreachable | computed | 5/5 | 5/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-conductor` | `org.apache.kafka:kafka-clients@4.2.1` `org/apache/kafka/common/security/oauthbearer/internals/secured/assertion/AssertionUtils.java:90` | SHA256withECDSA | unreachable | computed | 3/5 | 3/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-conductor` | `org.apache.logging.log4j:log4j-core@2.25.5` `org/apache/logging/log4j/core/util/NameUtil.java:59` | MD5 | unreachable | computed | 5/5 | 5/5 | 0/5 | 0/5 | 3/5 | 3/5 |
| `java-r-conductor` | `org.apache.tomcat.embed:tomcat-embed-core@11.0.25` `org/apache/tomcat/util/net/jsse/PEMFile.java:591` | MD5 | unreachable | annotators | 4/5 | 4/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-conductor` | `org.graalvm.truffle:truffle-api@25.0.5` `com/oracle/truffle/api/impl/asm/commons/SerialVersionUIDAdder.java:427` | SHA | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-conductor` | `org.mongodb:mongodb-driver-core@5.8.1` `com/mongodb/internal/HexUtils.java:54` | MD5 | reachable | annotators | 3/5 | 3/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-conductor` | `org.redisson:redisson@3.22.0` `org/redisson/RedissonSortedSet.java:138` | SHA-1 | unreachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 3/5 | 3/5 |
| `java-r-conductor` | `org.springframework.boot:spring-boot@4.1.1` `org/springframework/boot/system/ApplicationTemp.java:204` | SHA-1 | reachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 5/5 | 5/5 |
| `java-r-conductor` | `org.springframework.security:spring-security-core@7.1.1` `org/springframework/security/converter/RsaKeyConverters.java:154` | RSA | unreachable | computed | 2/5 | 2/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-conductor` | `org.springframework.security:spring-security-crypto@7.1.1` `org/springframework/security/crypto/encrypt/KeyStoreKeyFactory.java:89` | RSA | unreachable | computed | 1/5 | 1/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-conductor` | `org.springframework.security:spring-security-crypto@7.1.1` `org/springframework/security/crypto/encrypt/RsaKeyHelper.java:93` | RSA | unreachable | computed | 3/5 | 3/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-conductor` | `org.springframework.security:spring-security-crypto@7.1.1` `org/springframework/security/crypto/encrypt/RsaKeyHelper.java:156` | RSA | unreachable | computed | 5/5 | 5/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-conductor` | `org.springframework.security:spring-security-crypto@7.1.1` `org/springframework/security/crypto/encrypt/RsaKeyHelper.java:249` | RSA | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-conductor` | `org.springframework.security:spring-security-crypto@7.1.1` `org/springframework/security/crypto/password/LdapShaPasswordEncoder.java:113` | SHA | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-conductor` | `org.xerial:sqlite-jdbc@3.53.2.1` `org/sqlite/SQLiteJDBCLoader.java:139` | MD5 | unreachable | annotators | 4/5 | 4/5 | 0/5 | 0/5 | 3/5 | 3/5 |
| `java-r-conductor` | `redis.clients:jedis@7.4.1` `redis/clients/jedis/util/Hashing.java:24` | MD5 | unreachable | computed | 5/5 | 5/5 | 0/5 | 0/5 | 4/5 | 4/5 |
| `java-r-conductor` | `software.amazon.awssdk:utils@2.51.2` `software/amazon/awssdk/utils/Md5Utils.java:47` | MD5 | unreachable | annotators | 1/5 | 1/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-halo` | `com.h2database:h2@2.5.252` `org/h2/security/CipherFactory.java:158` | RSA | unreachable | annotators | 4/5 | 4/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-halo` | `com.j256.two-factor-auth:two-factor-auth@1.3` `com/j256/twofactorauth/TimeBasedOneTimePasswordUtil.java:559` | HmacSHA1 | reachable | annotators | 0/5 | 0/5 | 1/5 | 1/5 | 1/5 | 1/5 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/crypto/ECDH1PUEncrypter.java:265` | EC | unreachable | computed | 2/5 | 2/5 | 1/5 | 1/5 | 0/5 | 0/5 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/crypto/ECDH1PUEncrypter.java:267` | EC | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/crypto/ECDHEncrypter.java:255` | EC | unreachable | computed | 4/5 | 4/5 | 1/5 | 1/5 | 1/5 | 0/5 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/crypto/ECDHEncrypter.java:257` | EC | unreachable | computed | 0/5 | 0/5 | 1/5 | 0/5 | 0/5 | 0/5 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/crypto/impl/ECDH.java:169` | ECDH | unreachable | annotators | 2/5 | 2/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/jwk/ECKey.java:1702` | EC | unreachable | annotators | 2/5 | 2/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/jwk/ECKey.java:1767` | EC | unreachable | annotators | 2/5 | 2/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/jwk/PEMEncodedKeyParser.java:146` | RSA | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/jwk/RSAKey.java:2811` | RSA | reachable | annotators | 2/5 | 2/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/jwk/gen/ECKeyGenerator.java:79` | EC | unreachable | computed | 2/5 | 2/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/jwk/gen/ECKeyGenerator.java:81` | EC | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/jwk/gen/ECKeyGenerator.java:83` | EC | unreachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/jwk/gen/RSAKeyGenerator.java:91` | RSA | reachable | annotators | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `java-r-halo` | `com.nimbusds:nimbus-jose-jwt@10.9.1` `com/nimbusds/jose/util/X509CertUtils.java:280` | SHA-1 | unreachable | computed | 0/5 | 0/5 | 1/5 | 1/5 | 1/5 | 1/5 |
| `java-r-halo` | `commons-io:commons-io@2.22.0` `org/apache/commons/io/input/MessageDigestCalculatingInputStream.java:198` | MD5 | unreachable | computed | 1/5 | 1/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-halo` | `io.asyncer:r2dbc-mysql@1.4.3` `io/asyncer/r2dbc/mysql/authentication/MySqlAuthProvider.java:174` | RSA/ECB/OAEPWithSHA-1AndMGF1Padding | reachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-halo` | `org.mariadb:r2dbc-mariadb@1.4.2` `org/mariadb/r2dbc/authentication/standard/ParsecPasswordPlugin.java:102` | Ed25519 | reachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-halo` | `org.mariadb:r2dbc-mariadb@1.4.2` `org/mariadb/r2dbc/message/client/NativePasswordPacket.java:35` | SHA-1 | reachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-halo` | `org.postgresql:postgresql@42.7.14` `org/postgresql/util/PasswordUtil.java:121` | MD5 | unreachable | computed | 3/5 | 3/5 | 1/5 | 1/5 | 1/5 | 1/5 |
| `java-r-halo` | `org.springframework.boot:spring-boot@4.2.0` `org/springframework/boot/system/ApplicationTemp.java:197` | SHA-1 | unreachable | computed | 5/5 | 5/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-halo` | `org.springframework.security:spring-security-core@7.2.0` `org/springframework/security/converter/RsaKeyConverters.java:154` | RSA | unreachable | annotators | 1/5 | 1/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-halo` | `org.springframework.security:spring-security-crypto@7.2.0` `org/springframework/security/crypto/encrypt/KeyStoreKeyFactory.java:91` | RSA | unreachable | computed | 1/5 | 1/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-halo` | `org.springframework.security:spring-security-crypto@7.2.0` `org/springframework/security/crypto/encrypt/RsaKeyHelper.java:93` | RSA | unreachable | computed | 2/5 | 2/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-halo` | `org.springframework.security:spring-security-crypto@7.2.0` `org/springframework/security/crypto/encrypt/RsaKeyHelper.java:156` | RSA | unreachable | computed | 2/5 | 2/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-halo` | `org.springframework.security:spring-security-crypto@7.2.0` `org/springframework/security/crypto/encrypt/RsaKeyHelper.java:249` | RSA | unreachable | computed | 1/5 | 1/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-halo` | `org.springframework.security:spring-security-crypto@7.2.0` `org/springframework/security/crypto/password/LdapShaPasswordEncoder.java:113` | SHA | unreachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-halo` | `org.springframework.security:spring-security-web@7.2.0` `org/springframework/security/web/authentication/password/HaveIBeenPwnedRestApiPasswordChecker.java:107` | SHA-1 | unreachable | computed | 3/5 | 3/5 | 0/5 | 0/5 | 1/5 | 1/5 |
| `java-r-halo` | `org.springframework.security:spring-security-web@7.2.0` `org/springframework/security/web/authentication/password/HaveIBeenPwnedRestApiReactivePasswordChecker.java:102` | SHA-1 | unreachable | computed | 3/5 | 3/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `java-r-halo` | `org.springframework.security:spring-security-web@7.2.0` `org/springframework/security/web/authentication/www/DigestAuthUtils.java:183` | MD5 | unreachable | annotators | 3/5 | 3/5 | 1/5 | 1/5 | 1/5 | 1/5 |
| `python-r-moneyprinterturbo` | `ImageIO@2.37.3` `imageio/plugins/_bsdf.py:644` | MD5 | unreachable | annotators | 4/5 | 4/5 | 2/5 | 2/5 | 4/5 | 4/5 |
| `python-r-moneyprinterturbo` | `ImageIO@2.37.3` `imageio/plugins/_bsdf.py:770` | MD5 | unreachable | computed | 4/5 | 4/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `python-r-moneyprinterturbo` | `Jinja2@3.1.6` `jinja2/bccache.py:156` | SHA-1 | unreachable | annotators | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `python-r-moneyprinterturbo` | `Jinja2@3.1.6` `jinja2/loaders.py:661` | SHA-1 | unreachable | annotators | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `python-r-moneyprinterturbo` | `PyJWT@2.15.1` `jwt/algorithms.py:666` | RSA | reachable | annotators | 5/5 | 0/5 | 0/5 | 0/5 | 5/5 | 0/5 |
| `python-r-moneyprinterturbo` | `PyJWT@2.15.1` `jwt/algorithms.py:777` | EC | unreachable | annotators | 4/5 | 4/5 | 2/5 | 2/5 | 4/5 | 4/5 |
| `python-r-moneyprinterturbo` | `PyJWT@2.15.1` `jwt/algorithms.py:874` | EC | unreachable | annotators | 1/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `python-r-moneyprinterturbo` | `aiohttp@3.14.5` `aiohttp/client.py:1357` | SHA-1 | unreachable | computed | 1/5 | 1/5 | 2/5 | 2/5 | 3/5 | 3/5 |
| `python-r-moneyprinterturbo` | `aiohttp@3.14.5` `aiohttp/client_middleware_digest_auth.py:332` | SHA-1 | unreachable | annotators | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `python-r-moneyprinterturbo` | `aiohttp@3.14.5` `aiohttp/web_ws.py:338` | SHA-1 | unreachable | annotators | 5/5 | 5/5 | 2/5 | 2/5 | 4/5 | 4/5 |
| `python-r-moneyprinterturbo` | `botocore@1.43.121` `botocore/compat.py:146` | MD5 | reachable | computed | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `python-r-moneyprinterturbo` | `botocore@1.43.121` `botocore/credentials.py:858` | SHA-1 | reachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `python-r-moneyprinterturbo` | `botocore@1.43.121` `botocore/utils.py:3406` | SHA-1 | reachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `python-r-moneyprinterturbo` | `google-auth@2.55.2` `google/auth/crypt/_python_rsa.py:193` | RSA | unreachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `python-r-moneyprinterturbo` | `litellm@1.103.1` `litellm/integrations/s3_v2.py:529` | MD5 | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `python-r-moneyprinterturbo` | `litellm@1.103.1` `litellm/litellm_core_utils/get_model_cost_map.py:58` | SHA-1 | reachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `python-r-moneyprinterturbo` | `protobuf@5.29.6` `google/protobuf/proto_builder.py:68` | SHA-1 | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `python-r-moneyprinterturbo` | `redis@5.2.0` `redis/ocsp.py:136` | SHA-1 | unreachable | annotators | 3/5 | 3/5 | 2/5 | 2/5 | 4/5 | 4/5 |
| `python-r-moneyprinterturbo` | `requests@2.33.1` `requests/auth.py:148` | MD5 | unreachable | annotators | 4/5 | 4/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `python-r-moneyprinterturbo` | `requests@2.33.1` `requests/auth.py:156` | SHA-1 | unreachable | annotators | 4/5 | 4/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `python-r-strix` | `PyJWT@2.13.0` `jwt/algorithms.py:582` | RSA | unreachable | annotators | 5/5 | 0/5 | 1/5 | 0/5 | 3/5 | 0/5 |
| `python-r-strix` | `aiohttp@3.14.5` `aiohttp/client.py:1357` | SHA-1 | unreachable | computed | 5/5 | 5/5 | 1/5 | 1/5 | 3/5 | 3/5 |
| `python-r-strix` | `aiohttp@3.14.5` `aiohttp/web_ws.py:338` | SHA-1 | unreachable | annotators | 5/5 | 5/5 | 1/5 | 1/5 | 3/5 | 3/5 |
| `python-r-strix` | `botocore@1.44.19` `botocore/httpchecksum.py:169` | SHA-1 | unreachable | annotators | 3/5 | 3/5 | 1/5 | 1/5 | 3/5 | 3/5 |
| `python-r-strix` | `botocore@1.44.19` `botocore/utils.py:3420` | SHA-1 | reachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `python-r-strix` | `fsspec@2026.6.0` `fsspec/utils.py:316` | MD5 | unreachable | annotators | 4/5 | 4/5 | 1/5 | 1/5 | 3/5 | 3/5 |
| `python-r-strix` | `google-auth@2.55.1` `google/auth/crypt/_python_rsa.py:118` | RSA | unreachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `python-r-strix` | `google-auth@2.55.1` `google/auth/crypt/_python_rsa.py:186` | RSA | unreachable | annotators | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `python-r-strix` | `huggingface_hub@1.21.0` `huggingface_hub/_local_folder.py:473` | SHA-1 | unreachable | computed | 4/5 | 4/5 | 1/5 | 1/5 | 3/5 | 3/5 |
| `python-r-strix` | `litellm@1.112.2` `litellm/litellm_core_utils/get_model_cost_map.py:509` | SHA-1 | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `python-r-strix` | `openai-agents@0.19.0` `agents/mcp/util.py:427` | SHA-1 | unreachable | annotators | 1/5 | 1/5 | 1/5 | 1/5 | 3/5 | 3/5 |
| `python-r-strix` | `pypdf@6.14.2` `pypdf/_encryption.py:349` | MD5 | unreachable | annotators | 5/5 | 5/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `python-r-strix` | `pypdf@6.14.2` `pypdf/_writer.py:144` | MD5 | reachable | annotators | 4/5 | 4/5 | 0/5 | 0/5 | 2/5 | 2/5 |
| `python-r-strix` | `reportlab@5.0.0` `reportlab/lib/pdfencrypt.py:379` | MD5 | unreachable | annotators | 1/5 | 1/5 | 0/5 | 0/5 | 0/5 | 0/5 |
| `python-r-strix` | `reportlab@5.0.0` `reportlab/pdfgen/canvas.py:1135` | MD5 | unreachable | computed | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `python-r-strix` | `reportlab@5.0.0` `reportlab/pdfgen/canvas.py:1137` | MD5 | unreachable | computed | 1/5 | 0/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `python-r-strix` | `requests@2.34.2` `requests/auth.py:237` | SHA-1 | unreachable | annotators | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 | 5/5 |
| `python-r-strix` | `websockets@15.0.1` `websockets/utils.py:32` | SHA-1 | unreachable | annotators | 3/5 | 3/5 | 1/5 | 1/5 | 3/5 | 3/5 |

## Exact answers by inventory coverage

Each cell counts answers with the exact site and correct verdict over all opportunities in that group. Sites are counted once, opportunities once per repetition. Arm A never saw the inventory. This breakdown does not tell us which findings an agent read.

| Inventory evidence | Sites | A | B | C |
|---|---:|---:|---:|---:|
| No exact match | 161 | 0.352 (283/805) | 0.000 (0/805) | 0.174 (140/805) |
| Exact, wrong or unknown verdict | 58 | 0.552 (160/290) | 0.152 (44/290) | 0.383 (111/290) |
| Exact, correct verdict | 48 | 0.896 (215/240) | 0.979 (235/240) | 0.975 (234/240) |
