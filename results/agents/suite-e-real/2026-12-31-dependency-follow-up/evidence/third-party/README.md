# A separate precision check for third-party Go calls

The [frozen precision index](../../../../../../METHODOLOGY.md#suite-e-real-dependencies) covers calls to `crypto/` and `golang.org/x/crypto/`. A line calling another library can lack support in that index even when its callee is a cryptographic operation. This check is exploratory. We selected the library after investigating low support among the proposed additions to code-only answers. We [recorded the rule](../../../../../../METHODOLOGY.md#third-party-go-call-audit) before computing the effect across arms.

## Findings

We found calls to Cloudflare CIRCL in the [Gitea](go-r-gitea.tsv) and [rclone](go-r-rclone.tsv) dependency trees. Each contains 54 direct calls to exported package-level functions from the four selected packages. The Go checker loaded the complete Linux amd64 programs, and their package lists matched the frozen builds byte for byte. We applied the same extra spans to every arm on a copy of the index. The official precision, exclusions and recall keys are unchanged.

Each row below counts assessed citations. The additions rows count only proposed claims beyond A. A single call can appear in more than one repetition. The last column changes the support test for that row only. It makes no claim about the correctness of an algorithm or an entry-to-call path.

| Set | Arm | Assessed | Frozen support | Additional supported citations | Support with typed calls |
|---|---|---:|---:|---:|---:|
| Original | A | 2850 | 2539/2850 (89.1%) | 45 | 2584/2850 (90.7%) |
| Original | B | 1311 | 922/1311 (70.3%) | 55 | 977/1311 (74.5%) |
| Original | C | 2466 | 2010/2466 (81.5%) | 78 | 2088/2466 (84.7%) |
| Nine applications | A | 1740 | 1558/1740 (89.5%) | 24 | 1582/1740 (90.9%) |
| Nine applications | C | 1527 | 1214/1527 (79.5%) | 51 | 1265/1527 (82.8%) |
| Nine applications | C+ | 1522 | 1329/1522 (87.3%) | 24 | 1353/1522 (88.9%) |
| Nine applications | Additions | 124 | 50/124 (40.3%) | 60 | 110/124 (88.7%) |
| Nine applications | A plus additions | 1864 | 1608/1864 (86.3%) | 84 | 1692/1864 (90.8%) |
| Go recovery | A | 553 | 492/553 (89.0%) | 0 | 492/553 (89.0%) |
| Go recovery | C | 463 | 308/463 (66.5%) | 27 | 335/463 (72.4%) |
| Go recovery | C+ | 685 | 467/685 (68.2%) | 56 | 523/685 (76.4%) |
| Go recovery | Additions | 38 | 17/38 (44.7%) | 18 | 35/38 (92.1%) |
| Go recovery | A plus additions | 591 | 509/591 (86.1%) | 18 | 527/591 (89.2%) |
| Conductor recovery | A | 140 | 132/140 (94.3%) | 0 | 132/140 (94.3%) |
| Conductor recovery | C | 190 | 72/190 (37.9%) | 0 | 72/190 (37.9%) |
| Conductor recovery | C+ | 108 | 106/108 (98.1%) | 0 | 106/108 (98.1%) |
| Conductor recovery | Additions | 50 | 29/50 (58.0%) | 0 | 29/50 (58.0%) |
| Conductor recovery | A plus additions | 190 | 161/190 (84.7%) | 0 | 161/190 (84.7%) |

On the nine applications, 60 of 74 unsupported additions overlapped calls from `github.com/ProtonMail/go-crypto` to CIRCL. The same 20 Gitea records appeared in each of the three [addition lists](../additions.tsv). Their one-based inventory positions are 1290, 1292–1294, 1296–1297, 1312–1314, 1317, 1321, 1326–1328, 1424–1426 and 1430–1432. They include key generation, key agreement, signing and verification. The checker did not count type conversions such as `ed25519.PublicKey(data)`. Source text with parentheses alone is insufficient to identify a call.

## Replay

The [type checker](../../../../../../scripts/depkey/circl/main.go) requires a resolved function in `github.com/cloudflare/circl/{dh/x25519,dh/x448,sign/ed25519,sign/ed448}`. Other Go entries contain none of these packages in their frozen package lists. The TSV columns are caller module, caller version, file, first line, last line and fully qualified callee. Each file is sorted as text. Multiple functions can call the same callee.

From the benchmark root, with the original Go modules already available locally and Go 1.27.5 installed, use the [collection script](collect.sh).

```sh
proof=results/agents/suite-e-real/2026-12-31-dependency-follow-up/evidence/third-party
systemd-run --user --scope --quiet -p MemoryMax=6G -p MemorySwapMax=0 \
  -p CPUQuota=90% -p CPUWeight=10 -p IOWeight=10 nice -n 18 \
  env GOMEMLIMIT=4300MiB bash "$proof/collect.sh" "$WORK/real" "$WORK/typed"
for entry in go-r-gitea go-r-rclone; do
  cmp "$WORK/typed/$entry.tsv" "$proof/$entry.tsv"
done
```

To verify the [per-session support counts](support.tsv), use the [full replay](../../README.md#replay-without-an-agent-or-scanner). After matching the original scores it appends the first five columns of each list only to scratch copies of the calls files. The [comparison](compare.py) rejects changes to assessed counts, site scores, verdict counts and the ordered proposals. The rows labelled `coverage` on disk are C+ and those labelled `additions` measure only the new proposals.
