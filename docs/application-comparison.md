# Application reachability comparison

Use published dependencies to measure remote work. A local replacement in a synthetic Suite B application may be skipped before a request is made. Keep those paired controls for offline correctness.

Run from the repository root with Go modules already cached, an authorized SCANOSS CLI configuration, GNU time and Python 3. Use an unmodified v3 rules checkout and a new output directory. This sends versioned dependency graphs, project call sites and applicable rule conditions to the configured SCANOSS service at api.scanoss.com. The API key stays in the CLI configuration.

```sh
taskset -c 0-3 scripts/compare-application.sh "$CF" "$RULESET" work/application
python3 scripts/summarize-application.py work/application
```

The runner rotates three modes across three repetitions. Local uses offline mining. API disables fallback. Hybrid uses the default online behavior. Each scan starts with a separate empty mining cache. Local module sources and the server may already be warm. The client records elapsed seconds, peak process RSS in KiB, request and fallback durations in milliseconds, and dependency verdicts in bench/samples.tsv. Repeated counts do not prove equal findings. Compare location, component version, algorithm and verdict. An empty report is not evidence that an application uses no cryptography.

Check the raw phases and logs if the summary rejects a run. Reaching the request phase is necessary, and an API-only result can still omit most dependencies. Do not rank incomplete inventories by speed alone.
