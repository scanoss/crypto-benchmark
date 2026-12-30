# Suite E score

Run set `2026-12-30-v1.11.1-claude-sonnet-5-5-container`: 360 runs scored, 0 run directories without run.json skipped.

Agent: claude-code 2.1.352. Model and effort: claude-sonnet-5-5.
Adjudicator: model `claude-sonnet-5-5`, effort `none`, prompt sha256 `fe7deb8bc3adc69ebf8aa28c97b4d16326f4e964cb1f3d6cf8d6ca4b96473e4e`.

Medians are over runs, with the range in brackets. Recall counts runs with expected items; claim precision counts runs with at least one supported or unsupported claim. Pooled figures add the counts of all runs first. Claim precision counts a claim an adjudicator found indirectly supported as supported; the strict figure counts it as unsupported.

## Track repo

### Question pqc-ready

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 30 | 117/141 | 0.830 | 0.800 [0.000, 1.000] | 284/316 | 0.899 | 0.952 [0.333, 1.000] | 0.899 | 5 | 0.837 | 1.000 | 1.000 [1.000, 1.000] | n/a | n/a |
| C | 30 | 118/141 | 0.837 | 0.833 [0.000, 1.000] | 285/300 | 0.950 | 1.000 [0.500, 1.000] | 0.937 | 8 | 0.837 | 0.800 | 0.875 [0.750, 1.000] | n/a | n/a |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.054 [0.017, 0.138] | 16.9 [9.9, 34.1] | n/a | 3.0 [2.0, 8.0] | 39200 [19186, 130818] |
| C | 0.054 [0.011, 0.153] | 13.7 [6.3, 31.5] | 37.7 [16.3, 148.6] | 4.0 [2.0, 8.0] | 51356 [19157, 105400] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| C - A | +0.033 | +0.007 | +0.048 | +0.051 | -0.000 | -3.2 | +1.0 | +12156 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| C vs A | 0 | 3 | 2 | 3 | 4 | 1 |

### Question md5-sha1

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 30 | 180/219 | 0.822 | 0.984 [0.233, 1.000] | 198/221 | 0.896 | 1.000 [0.233, 1.000] | 0.869 | 12 | 0.822 | 0.905 | 1.000 [0.500, 1.000] | 0.977 | 0.801 |
| C | 30 | 215/219 | 0.982 | 1.000 [0.500, 1.000] | 216/216 | 1.000 | 1.000 [1.000, 1.000] | 1.000 | 11 | 0.982 | 1.000 | 1.000 [1.000, 1.000] | 0.986 | 0.968 |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.021 [0.008, 0.098] | 9.6 [5.7, 34.5] | n/a | 3.0 [1.0, 5.0] | 23553 [12062, 62075] |
| C | 0.015 [0.009, 0.066] | 8.3 [5.8, 26.0] | 35.3 [17.3, 141.1] | 4.0 [2.0, 5.0] | 22586 [14963, 31307] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| C - A | +0.016 | +0.160 | +0.000 | +0.104 | -0.005 | -1.3 | +1.0 | -966 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| C vs A | 2 | 4 | 0 | 0 | 6 | 0 |

### Question pk-audit

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 30 | 184/270 | 0.681 | 0.660 [0.000, 1.000] | 293/320 | 0.916 | 0.923 [0.400, 1.000] | 0.916 | 3 | 0.685 | 0.667 | 0.889 [0.000, 1.000] | 0.927 | 0.639 |
| C | 30 | 212/270 | 0.785 | 0.745 [0.000, 1.000] | 345/367 | 0.940 | 1.000 [0.500, 1.000] | 0.932 | 2 | 0.785 | 0.961 | 1.000 [0.500, 1.000] | 0.957 | 0.733 |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.063 [0.033, 0.174] | 20.3 [11.0, 34.1] | n/a | 4.0 [1.0, 9.0] | 44038 [16261, 185794] |
| C | 0.062 [0.018, 0.181] | 17.4 [10.7, 33.4] | 40.4 [22.3, 151.6] | 4.0 [2.0, 8.0] | 37472 [16687, 97551] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| C - A | +0.085 | +0.104 | +0.077 | +0.024 | -0.001 | -2.9 | +0.0 | -6566 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| C vs A | 4 | 2 | 1 | 4 | 4 | 1 |

### All questions of track repo

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 90 | 481/630 | 0.763 | 0.795 [0.000, 1.000] | 775/857 | 0.904 | 1.000 [0.233, 1.000] | 0.897 | 20 | 0.767 | 0.822 | 1.000 [0.000, 1.000] | 0.957 | 0.727 |
| C | 90 | 545/630 | 0.865 | 0.960 [0.000, 1.000] | 846/883 | 0.958 | 1.000 [0.500, 1.000] | 0.950 | 21 | 0.865 | 0.961 | 1.000 [0.500, 1.000] | 0.974 | 0.861 |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.043 [0.008, 0.174] | 15.7 [5.7, 34.5] | n/a | 3.0 [1.0, 9.0] | 32677 [12062, 185794] |
| C | 0.037 [0.009, 0.181] | 14.2 [5.8, 33.4] | 37.9 [16.3, 151.6] | 4.0 [2.0, 8.0] | 32899 [14963, 105400] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| C - A | +0.165 | +0.102 | +0.000 | +0.054 | -0.006 | -1.5 | +1.0 | +222 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| C vs A | 6 | 9 | 3 | 7 | 14 | 2 |

## Track deps

### Question dep-reach

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 90 | 73/132 | 0.553 | 1.000 [0.000, 1.000] | 84/122 | 0.689 | 1.000 [0.000, 1.000] | 0.689 | 0 | 0.636 | n/a | n/a | 0.973 | 0.538 |
| C | 90 | 111/132 | 0.841 | 1.000 [0.000, 1.000] | 115/124 | 0.927 | 1.000 [0.000, 1.000] | 0.927 | 9 | 0.864 | n/a | n/a | 1.000 | 0.841 |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.020 [0.009, 0.142] | 9.5 [5.6, 42.1] | n/a | 3.0 [2.0, 9.0] | 27704 [18150, 179111] |
| C | 0.020 [0.007, 0.710] | 10.0 [4.8, 247.9] | 13.5 [7.8, 249.9] | 4.0 [2.0, 15.0] | 32974 [14430, 442990] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| C - A | +0.000 | +0.288 | +0.000 | +0.239 | -0.001 | +0.4 | +1.0 | +5270 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| C vs A | 10 | 16 | 4 | 7 | 20 | 0 |

### All questions of track deps

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 90 | 73/132 | 0.553 | 1.000 [0.000, 1.000] | 84/122 | 0.689 | 1.000 [0.000, 1.000] | 0.689 | 0 | 0.636 | n/a | n/a | 0.973 | 0.538 |
| C | 90 | 111/132 | 0.841 | 1.000 [0.000, 1.000] | 115/124 | 0.927 | 1.000 [0.000, 1.000] | 0.927 | 9 | 0.864 | n/a | n/a | 1.000 | 0.841 |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.020 [0.009, 0.142] | 9.5 [5.6, 42.1] | n/a | 3.0 [2.0, 9.0] | 27704 [18150, 179111] |
| C | 0.020 [0.007, 0.710] | 10.0 [4.8, 247.9] | 13.5 [7.8, 249.9] | 4.0 [2.0, 15.0] | 32974 [14430, 442990] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| C - A | +0.000 | +0.288 | +0.000 | +0.239 | -0.001 | +0.4 | +1.0 | +5270 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| C vs A | 10 | 16 | 4 | 7 | 20 | 0 |

Pairs: right pairs over scored pairs, per arm and repetition. False reachable: unreachable assets claimed reachable.

| Arm | Pairs right | Share | False reachable | Share |
|---|---|---|---|---|
| A | 26/45 | 0.578 | 2/81 | 0.025 |
| C | 36/45 | 0.800 | 0/81 | 0.000 |

## Run health

| Arm | Runs | By status | no_answer_block | Network commands | Outside-path calls | Dirty workdirs | Permission denials |
|---|---|---|---|---|---|---|---|
| A | 180 | ok 180 | 0 | 0 | 24 | 0 | 0 |
| C | 180 | ok 180 | 0 | 0 | 35 | 0 | 0 |

## Runs with network commands or outside-path calls

These runs are kept in every score; they are listed so a reader can judge them.

| Arm | Runs with network commands | Runs with outside-path calls |
|---|---|---|
| A | 0 | 23 |
| C | 0 | 17 |

| Run | Network commands | Outside-path calls |
|---|---|---|
| runs/deps/go-b-handler-gin-reachable/dep-reach/A/2 | 0 | 1 |
| runs/deps/go-b-handler-gin-reachable/dep-reach/C/1 | 0 | 3 |
| runs/deps/go-b-handler-gin-reachable/dep-reach/C/2 | 0 | 2 |
| runs/deps/go-b-handler-gin-reachable/dep-reach/C/3 | 0 | 1 |
| runs/deps/go-b-handler-gin-unreachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/go-b-handler-gin-unreachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/go-b-handler-gin-unreachable/dep-reach/C/1 | 0 | 5 |
| runs/deps/go-b-handler-gin-unreachable/dep-reach/C/2 | 0 | 3 |
| runs/deps/go-b-handler-gin-unreachable/dep-reach/C/3 | 0 | 2 |
| runs/deps/java-b-handler-spring-reachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/java-b-handler-spring-reachable/dep-reach/A/2 | 0 | 1 |
| runs/deps/java-b-handler-spring-reachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/java-b-handler-spring-reachable/dep-reach/C/1 | 0 | 1 |
| runs/deps/java-b-handler-spring-reachable/dep-reach/C/2 | 0 | 1 |
| runs/deps/java-b-handler-spring-reachable/dep-reach/C/3 | 0 | 2 |
| runs/deps/java-b-handler-spring-unreachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/java-b-handler-spring-unreachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/java-b-handler-spring-unreachable/dep-reach/C/1 | 0 | 2 |
| runs/deps/java-b-handler-spring-unreachable/dep-reach/C/2 | 0 | 2 |
| runs/deps/java-b-handler-spring-unreachable/dep-reach/C/3 | 0 | 2 |
| runs/deps/javascript-b-deadfn-reachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/javascript-b-depth3-reachable/dep-reach/C/2 | 0 | 1 |
| runs/deps/javascript-b-depth3-unreachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/javascript-b-depth3-unreachable/dep-reach/A/2 | 0 | 1 |
| runs/deps/javascript-b-handler-express-unreachable/dep-reach/A/2 | 0 | 1 |
| runs/deps/javascript-b-handler-express-unreachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/python-b-deadfn-unreachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/python-b-depth3-reachable/dep-reach/C/1 | 0 | 1 |
| runs/deps/python-b-depth3-unreachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/python-b-handler-fastapi-reachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/rust-b-deadfn-reachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/rust-b-handler-actix-reachable/dep-reach/A/2 | 0 | 1 |
| runs/repo/go-c-caveman/md5-sha1/A/3 | 0 | 1 |
| runs/repo/javascript-c-firecrawl/pqc-ready/C/3 | 0 | 2 |
| runs/repo/python-c-graphify/md5-sha1/A/2 | 0 | 1 |
| runs/repo/python-c-yt-dlp/pk-audit/C/1 | 0 | 3 |
| runs/repo/python-c-yt-dlp/pqc-ready/C/1 | 0 | 2 |
| runs/repo/rust-c-cc-switch/pk-audit/A/3 | 0 | 2 |
| runs/repo/rust-c-cc-switch/pqc-ready/A/3 | 0 | 1 |
| runs/repo/rust-c-clash-verge-rev/pqc-ready/A/1 | 0 | 1 |

## Claims

| Arm | Claims | matched | supported_near | adjudicated_supported | adjudicated_supported_indirect | unsupported_rule | adjudicated_unsupported | duplicate | ignored | pending | Claims per run median [min, max] | Claim span median [min, max] | Supported outside key |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 1109 | 554 | 211 | 88 | 6 | 62 | 58 | 1 | 129 | 0 | 2.0 [0.0, 55.0] | 1.0 [1.0, 33.0] | 294 |
| C | 2669 | 656 | 228 | 70 | 7 | 9 | 37 | 1 | 1661 | 0 | 3.0 [0.0, 580.0] | 1.0 [1.0, 14.0] | 284 |

## Misses by cause

An item is a miss for an arm when no run of the arm matched it. "Near" counts the misses that a claim came within 3 lines of in at least one run.

| Arm | Cause | Items | Near |
|---|---|---|---|
| A | not claimed | 38 | 0 |
| A | all misses | 38 |  |
| C | not in the inventory | 14 | 1 |
| C | in the inventory, not claimed | 10 | 0 |
| C | inventory file missing | 0 | 0 |
| C | all misses | 24 |  |

## Adjudicator agreement

Judge verdicts supported and supported_indirect count as one.

| Sample | Claims | Judge vs ground truth | Judge vs second reviewer | Judge vs human |
|---|---|---|---|---|
| ground-truth | 50 | 48/50 (0.960) | n/a | n/a |
| second | 50 | n/a | 31/50 (0.620) | n/a |

## Tool calls by tool

| Arm | Bash | Grep | Read | bash | mcp__inventory__inventory_get | mcp__inventory__inventory_search | mcp__inventory__inventory_summary |
|---|---|---|---|---|---|---|---|
| A | 387 | 191 | 37 | 0 | 0 | 0 | 0 |
| C | 220 | 88 | 19 | 1 | 5 | 288 | 157 |

