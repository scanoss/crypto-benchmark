# Which application function reaches the cryptography?

The scanner's export answers this for every dependency finding it calls reachable. Our converter dropped the answer before any agent saw it. In the archived scans of eight applications, 546 findings are reachable and all 546 routes start in the repository's own code, with file and line. The published inventories kept only the functions entered by a recorded call, so they left out that first function and, in Python, every import.

This is a post hoc check of saved exports. No scan or agent ran for it. The published inventories, answers and scores stay as they are.

## Consequences

- Arms B and C of every real-dependency comparison so far used inventories without the application function. Their results do not measure what that evidence is worth.
- The [Go audit](../transitive/) said that the Prometheus chain omits the application call site. The export has it, at `discovery/azure/azure.go:406`. That page is corrected.
- "Nonempty chain" was weak evidence. In Halo, 30 of the 46 published chains held one frame, the JDK call itself.

`cbench agent-inventory --routes` now writes the whole route. Without the flag the output is unchanged. We rebuilt eight archived inventories and the three recovered ones from their exports, byte for byte.

## Do the routes match the source?

Each step gives a line in the previous function's file. [check.py](check.py) opens that line and looks for the name of the function the step enters. An import has no line, so the file must name the module.

| Scans | Findings with a route | Start in the repository | Every step confirmed | Steps confirmed |
|---|---:|---:|---:|---:|
| Original, Go (5) | 308 | 308 | 301 | 1,486 of 1,520 |
| Original, Java (Halo) | 46 | 46 | 46 | 100 of 100 |
| Original, Python (2) | 192 | 192 | 192 | 1,568 of 1,568 |
| Recovered, Go (Memos, rclone) | 365 | 365 | 353 | 1,816 of 1,864 |
| Recovered, Java (Conductor) | 64 | 64 | 39 | 474 of 541 |

Of the 149 [steps not confirmed](unconfirmed.tsv), 142 are in a file that the prepared dependencies do not have. Seven name something else on that line. The original Conductor scan failed and has no route. Counts by application and depth are in [summary.tsv](summary.tsv).

A confirmed step means the call is written there. It does not mean the call runs, that a dynamic call picks that target, or that the finding is a correct detection. A route starts at the application function that enters the dependency, not at `main`. In Memos some start in the web frontend.

## Conditions on the way

The routes do not say which conditions guard a call. [conditions.tsv](conditions.tsv) lists the `if` statements around the calls of the Go routes, from the source.

| Scans | Routes | Any `if` | Other than an error check | A boolean field |
|---|---:|---:|---:|---:|
| Original Go | 308 | 151 | 143 | 34 |
| Recovered Go | 365 | 205 | 194 | 16 |

Early returns, `switch` cases and conditions checked further up are not counted, so these are minimums.

We read the source behind the fields that a build can fix to one value. Six routes cross a branch that the application leaves off. Three go through Storj's `UsePeerCAWhitelist`, which uplink sets to false. Three go through CertMagic's `ReusePrivateKeys`, which Gitea never sets. This is not a full review of the 50. Reading a default is not enough to rule a branch out. Storj's own field carries a tag with a different default for release builds, applied by a configuration library.

So a disabled branch is rare here, and an unreported condition is common. Naming the condition with its file and line would help on about half of the Go routes.

## Replay

`routes.jsonl` holds the first route of each finding. With the [prepared working tree](../../../../../scripts/prepare-suite-e-real.sh) in `WORK`:

```sh
R=results/agents/suite-e-real/2026-12-31-dependency-follow-up/routes
python3 "$R/check.py" verify "$WORK" "$R"
go run ./scripts/routeconditions "$WORK" "$R/routes.jsonl" > "$R/conditions.tsv"
```
