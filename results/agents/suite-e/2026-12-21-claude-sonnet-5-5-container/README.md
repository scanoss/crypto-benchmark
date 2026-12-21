# Suite E, run set 2026-12-21-claude-sonnet-5-5-container

The second run set of [suite E](../../../../METHODOLOGY.md#suite-e-container-run-set): arms A and C again, 360 runs, each agent in a container with a free shell. The [report](../../suite-e.md#second-run-set-a-free-shell) reads it beside the [first run set](../2026-12-21-claude-sonnet-5-5/README.md), which also explains the files. This set has no `second` or `human` column filled in `judge-agreement.tsv`, and one score, `score.md`.

## Run record

- **Rules and harness** in commit `e3b96b4`, pushed before any of these runs.
- **Agent:** Claude Code 2.1.352, `claude-sonnet-5-5`, no effort flag, in the image built from [docker/suite-e-agent](../../../../docker/suite-e-agent/Dockerfile). Each `run.json` has the id of the image.
- **Unchanged:** inventories, questions, prompts, limits per run, answer key, scoring rules, price table and adjudicator prompt.
- **Result:** 360 of 360 runs `ok`, 0 tool calls refused, 0 network commands. USD 15.57 at list prices, on a subscription.
- **Dates:** run, judged and scored on 2026-12-21.

```bash
docker build -t cbench-suite-e-agent:2.1.352 docker/suite-e-agent
scripts/run-agent-suite-e.sh "$CF" "$WORK" 2026-12-21-claude-sonnet-5-5-container claude-sonnet-5-5 \
  --container cbench-suite-e-agent:2.1.352 --arm A,C --parallel 3 --stop-at-usage five_hour=0.80,seven_day=0.75
cbench agent-judge --run results/agents/suite-e/2026-12-21-claude-sonnet-5-5-container --corpus "$WORK/corpus" \
  --model claude-sonnet-5-5 --parallel 4
cbench agent-score --run results/agents/suite-e/2026-12-21-claude-sonnet-5-5-container --corpus "$WORK/corpus" \
  --inventory results/agents/suite-e/inventory
scripts/suite-e-location-view.py results/agents/suite-e/2026-12-21-claude-sonnet-5-5{,-container}
```

## Deviations

1. **The run set stopped once.** After 113 runs the operator's login was renewed on the host, which ended the token a run was using. That run was not recorded, as the rules say, and the same command continued the set.
2. **32 calls name a path outside the work directory.** Most are search patterns that look like paths, relative paths that stay inside after a `cd`, files in the container's `/tmp`, and the agent's own stored tool output. Nothing of the host is mounted besides the checkout and, in arm C, the inventory and its server.
