# Checking the Go citations after inventory recovery

[Application and arm totals](../../tables.md#supplemental-go-recovery-check--three-repetitions) · [Code and standard inventory](../control/runs.jsonl) · [Inventory with coverage guidance](../coverage/runs.jsonl)

The same two hybrid inventories were available in C and C+. An assessed citation needs to overlap a call in the frozen source index. A citation may describe code in a published module that is absent from this build.

| Reason a citation lacked support | A | C | C+ |
|---|---:|---:|---:|
| Unlocated by the original matcher | 0 | 91 | 72 |
| Located, supported by the separate CIRCL check | 0 | 27 | 56 |
| Located, still unsupported by either index | 61 | 37 | 90 |
| **Unsupported in the frozen score** | **61** | **155** | **218** |
| All assessed claims | 553 | 463 | 685 |

## Unlocated citations

Every [unlocated C claim](control-unlocated.tsv) and [unlocated C+ claim](coverage-unlocated.tsv) overlapped an inventory record. Using each record's exact module and version, we found the pin in the application's `go.mod` and the module absent from both the prepared dependency sources and the selected Linux package list. The [11 pins](modules.tsv) include modules required for other targets and tooling. Their presence in the manifest alone says nothing about reachability from the chosen entry point.

To check all 163 citations, use the [prepared applications](../../README.md#replay-without-an-agent-or-scanner) and run from the benchmark root.

```sh
go_evidence=results/agents/suite-e-real/2026-12-31-dependency-follow-up/go-recovery/evidence
python3 "$go_evidence/check-modules.py" "$WORK/real" >"$WORK/modules.tsv"
cmp "$WORK/modules.tsv" "$go_evidence/modules.tsv"
```

## Located citations

The [separate type check](../../evidence/third-party/README.md) verified calls that the standard index does not cover. If those spans are accepted, precision on all assessed claims becomes 89.0% for A, 72.4% for C and 76.4% for C+. Recall and verdict counts remain unchanged.

The remaining rows include different kinds of evidence. In the [first rclone C+ answer](../coverage/runs/real/go-r-rclone/dep-reach-real/C/1/answer.md), claims 184–186 cite lines 32–34 of `digest.go` in `github.com/go-resty/resty/v2`. The source stores the `md5.New` function in a map. Claim 86 cites `ssh/keys.go` line 965 in `golang.org/x/crypto`, a conversion to an Ed25519 public key. Neither location calls the named cryptographic function. Both are useful distinctions when comparing a general-purpose inventory with a call-based key. These examples do not classify the full residual.

The [component check](../../evidence/README.md#when-a-file-name-belongs-to-another-dependency) also found citations assigned to the wrong file by uniqueness. Those are already in the last unsupported group above. Do not count them again.
