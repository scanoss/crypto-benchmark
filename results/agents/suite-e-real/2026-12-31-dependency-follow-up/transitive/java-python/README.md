# Transitive reachability in Java and Python

In the four Java and Python applications, 65 of 108 labelled sites are at least two dependencies away. Ten of the 65 are labelled reachable. The archived hybrid inventories give the right verdict for one of the ten. On Conductor's four, a later recovered inventory locates three and gives a verdict for none.

This follows the [Go audit](../) under rules [registered before grouping](https://github.com/scanoss/crypto-benchmark/commit/2a8620618dbfbe5a9a3321c9ec56d75efff6176f). It regroups existing runs and changes no score. Depth here comes from the package manager, so do not add these counts to the Go ones.

## Inventory evidence

| Scans | Depth | Reference | Sites | Located | Correct | Wrong | Unknown | Missing |
|---|---|---|---:|---:|---:|---:|---:|---:|
| Java, original | Direct | Reachable | 7 | 3 | 1 | 0 | 2 | 4 |
| Java, original | Direct | Unreachable | 18 | 1 | 0 | 0 | 1 | 17 |
| Java, original | Transitive | Reachable | 6 | 1 | 1 | 0 | 0 | 5 |
| Java, original | Transitive | Unreachable | 39 | 15 | 0 | 0 | 15 | 24 |
| Python, original | Direct | Reachable | 3 | 2 | 1 | 0 | 1 | 1 |
| Python, original | Direct | Unreachable | 15 | 12 | 7 | 2 | 3 | 3 |
| Python, original | Transitive | Reachable | 4 | 4 | 0 | 1 | 3 | 0 |
| Python, original | Transitive | Unreachable | 16 | 14 | 5 | 0 | 9 | 2 |
| Conductor, recovered | Direct | Reachable | 3 | 2 | 0 | 1 | 1 | 1 |
| Conductor, recovered | Direct | Unreachable | 17 | 9 | 5 | 0 | 4 | 8 |
| Conductor, recovered | Transitive | Reachable | 4 | 3 | 0 | 0 | 3 | 1 |
| Conductor, recovered | Transitive | Unreachable | 15 | 5 | 4 | 0 | 1 | 10 |

Conductor's original scan failed, so its 39 sites count as missing in the Java rows. The recovered rows are the same application again.

**What limits Java and Python is the verdict.** In Go most reachable sites were missing. Here the scanner locates all four Python sites, and answers `unknown` for three and `unreachable` for one. All four are in botocore. All of the labels for transitive reachable sites except one rest on the agreement of two annotators.

## Agent results on the same sites

Correct location and verdict over sites times repetitions. A reads the code, B has the inventory only, C has both.

| Cohort | Depth | Reference | Opportunities per arm | A | B | C | C+ |
|---|---|---|---:|---:|---:|---:|---:|
| Java, first run set | Transitive | Reachable | 30 | 21 | 5 | 12 | - |
| Java, first run set | Transitive | Unreachable | 195 | 69 | 4 | 17 | - |
| Python, first run set | Transitive | Reachable | 20 | 0 | 0 | 0 | - |
| Python, first run set | Transitive | Unreachable | 80 | 58 | 37 | 54 | - |
| Java, follow-up | Transitive | Reachable | 18 | 11 | - | 8 | 8 |
| Java, follow-up | Transitive | Unreachable | 117 | 51 | - | 14 | 43 |
| Python, follow-up | Transitive | Reachable | 12 | 0 | - | 0 | 0 |
| Python, follow-up | Transitive | Unreachable | 48 | 31 | - | 21 | 39 |
| Conductor, recovered input | Transitive | Reachable | 12 | 5 | - | 0 | 4 |
| Conductor, recovered input | Transitive | Unreachable | 45 | 19 | - | 14 | 18 |

No agent in any arm found a botocore site, with the source at hand. That is four sites in one library, so it shows a gap, not a rate. In Java the agent reading code did better than with the inventory. Both had the dependency sources prepared for them, and [no inventory showed the application function](../../routes/).

## Replay

```sh
D=results/agents/suite-e-real/2026-12-31-dependency-follow-up/transitive/java-python
python3 -B "$D/test_audit.py"
```

To resolve the dependencies again, with the [prepared working tree](../../../../../../scripts/prepare-suite-e-real.sh) in `WORK`:

```sh
"$D/edges.sh" "$WORK" "$OUT"
uv run --no-project --with packaging python "$D/locked.py" "$WORK" "$OUT"
python3 "$D/audit.py" "$OUT" "$D"
```

Both scripts stop if the resolved versions differ from those of the key. They matched exactly for the four applications. Tables: [modules](modules.tsv), [sites](sites.tsv), [all counts](summary.tsv).
