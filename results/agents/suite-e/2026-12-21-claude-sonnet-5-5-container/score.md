# Suite E score

Run set `2026-12-21-claude-sonnet-5-5-container`: 360 runs scored, 0 run directories without run.json skipped.

Agent: claude-code 2.1.352. Model and effort: claude-sonnet-5-5.
Adjudicator: model `claude-sonnet-5-5`, effort `none`, prompt sha256 `fe7deb8bc3adc69ebf8aa28c97b4d16326f4e964cb1f3d6cf8d6ca4b96473e4e`.

Medians are over runs, with the range in brackets. Recall counts runs with expected items; claim precision counts runs with at least one supported or unsupported claim. Pooled figures add the counts of all runs first. Claim precision counts a claim an adjudicator found indirectly supported as supported; the strict figure counts it as unsupported.

## Track repo

### Question pqc-ready

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 30 | 122/141 | 0.865 | 0.800 [0.000, 1.000] | 263/297 | 0.886 | 0.857 [0.000, 1.000] | 0.886 | 5 | 0.865 | 1.000 | 1.000 [1.000, 1.000] | n/a | n/a |
| C | 30 | 111/141 | 0.787 | 0.500 [0.000, 1.000] | 325/341 | 0.953 | 1.000 [0.333, 1.000] | 0.944 | 8 | 0.787 | 0.867 | 1.000 [0.750, 1.000] | n/a | n/a |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.056 [0.027, 0.123] | 17.2 [8.8, 24.6] | n/a | 4.0 [1.0, 6.0] | 39936 [17124, 119743] |
| C | 0.042 [0.010, 0.178] | 15.5 [9.7, 29.1] | 112.9 [33.7, 298.8] | 3.0 [2.0, 7.0] | 37898 [22167, 86791] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| C - A | -0.300 | -0.078 | +0.143 | +0.068 | -0.014 | -1.7 | -1.0 | -2038 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| C vs A | 0 | 3 | 2 | 5 | 2 | 1 |

### Question md5-sha1

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 30 | 178/219 | 0.813 | 1.000 [0.000, 1.000] | 187/217 | 0.862 | 1.000 [0.000, 1.000] | 0.853 | 12 | 0.813 | 0.857 | 1.000 [0.000, 1.000] | 0.869 | 0.704 |
| C | 30 | 201/219 | 0.918 | 1.000 [0.500, 1.000] | 204/204 | 1.000 | 1.000 [1.000, 1.000] | 1.000 | 12 | 0.918 | 0.952 | 1.000 [0.833, 1.000] | 0.944 | 0.866 |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.020 [0.006, 0.092] | 10.9 [5.5, 38.5] | n/a | 2.0 [1.0, 4.0] | 21350 [12095, 53636] |
| C | 0.016 [0.008, 0.061] | 9.0 [6.0, 28.2] | 117.0 [30.6, 286.0] | 4.0 [2.0, 5.0] | 22571 [14981, 40342] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| C - A | +0.000 | +0.105 | +0.000 | +0.138 | -0.004 | -2.0 | +2.0 | +1222 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| C vs A | 0 | 5 | 1 | 0 | 6 | 0 |

### Question pk-audit

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 30 | 131/270 | 0.485 | 0.468 [0.000, 1.000] | 269/297 | 0.906 | 0.957 [0.500, 1.000] | 0.906 | 3 | 0.485 | 0.451 | 0.500 [0.000, 1.000] | 0.925 | 0.344 |
| C | 30 | 195/270 | 0.722 | 0.723 [0.000, 1.000] | 342/356 | 0.961 | 1.000 [0.429, 1.000] | 0.952 | 4 | 0.733 | 0.706 | 0.750 [0.000, 1.000] | 1.000 | 0.744 |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.068 [0.028, 0.190] | 21.4 [11.7, 42.5] | n/a | 4.0 [2.0, 7.0] | 45658 [21862, 161974] |
| C | 0.050 [0.015, 0.152] | 17.0 [10.2, 33.5] | 111.8 [35.9, 295.4] | 3.0 [2.0, 8.0] | 34504 [22463, 76567] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| C - A | +0.255 | +0.237 | +0.043 | +0.055 | -0.018 | -4.4 | -1.0 | -11155 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| C vs A | 4 | 2 | 1 | 5 | 3 | 1 |

### All questions of track repo

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 90 | 431/630 | 0.684 | 0.785 [0.000, 1.000] | 719/811 | 0.887 | 0.975 [0.000, 1.000] | 0.884 | 20 | 0.684 | 0.713 | 1.000 [0.000, 1.000] | 0.884 | 0.540 |
| C | 90 | 507/630 | 0.805 | 0.769 [0.000, 1.000] | 871/901 | 0.967 | 1.000 [0.333, 1.000] | 0.960 | 24 | 0.810 | 0.845 | 1.000 [0.000, 1.000] | 0.967 | 0.811 |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.048 [0.006, 0.190] | 17.2 [5.5, 42.5] | n/a | 3.0 [1.0, 7.0] | 36038 [12095, 161974] |
| C | 0.035 [0.008, 0.178] | 14.0 [6.0, 33.5] | 114.6 [30.6, 298.8] | 3.0 [2.0, 8.0] | 30550 [14981, 86791] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| C - A | -0.015 | +0.121 | +0.025 | +0.080 | -0.013 | -3.2 | +0.0 | -5488 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| C vs A | 4 | 10 | 4 | 10 | 11 | 2 |

## Track deps

### Question dep-reach

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 90 | 73/132 | 0.553 | 1.000 [0.000, 1.000] | 84/121 | 0.694 | 1.000 [0.000, 1.000] | 0.694 | 0 | 0.636 | n/a | n/a | 1.000 | 0.553 |
| C | 90 | 132/132 | 1.000 | 1.000 [1.000, 1.000] | 132/132 | 1.000 | 1.000 [1.000, 1.000] | 1.000 | 0 | 1.000 | n/a | n/a | 1.000 | 1.000 |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.020 [0.011, 0.129] | 10.0 [6.3, 37.6] | n/a | 3.0 [2.0, 9.0] | 28185 [18817, 152470] |
| C | 0.019 [0.007, 0.200] | 10.1 [5.1, 67.9] | 24.2 [8.3, 1745.6] | 3.0 [1.0, 9.0] | 30348 [14210, 211312] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| C - A | +0.000 | +0.447 | +0.000 | +0.306 | -0.001 | +0.0 | +0.0 | +2162 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| C vs A | 13 | 17 | 0 | 10 | 20 | 0 |

### All questions of track deps

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 90 | 73/132 | 0.553 | 1.000 [0.000, 1.000] | 84/121 | 0.694 | 1.000 [0.000, 1.000] | 0.694 | 0 | 0.636 | n/a | n/a | 1.000 | 0.553 |
| C | 90 | 132/132 | 1.000 | 1.000 [1.000, 1.000] | 132/132 | 1.000 | 1.000 [1.000, 1.000] | 1.000 | 0 | 1.000 | n/a | n/a | 1.000 | 1.000 |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.020 [0.011, 0.129] | 10.0 [6.3, 37.6] | n/a | 3.0 [2.0, 9.0] | 28185 [18817, 152470] |
| C | 0.019 [0.007, 0.200] | 10.1 [5.1, 67.9] | 24.2 [8.3, 1745.6] | 3.0 [1.0, 9.0] | 30348 [14210, 211312] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| C - A | +0.000 | +0.447 | +0.000 | +0.306 | -0.001 | +0.0 | +0.0 | +2162 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| C vs A | 13 | 17 | 0 | 10 | 20 | 0 |

Pairs: right pairs over scored pairs, per arm and repetition. False reachable: unreachable assets claimed reachable.

| Arm | Pairs right | Share | False reachable | Share |
|---|---|---|---|---|
| A | 27/45 | 0.600 | 0/81 | 0.000 |
| C | 45/45 | 1.000 | 0/81 | 0.000 |

## Run health

| Arm | Runs | By status | no_answer_block | Network commands | Outside-path calls | Dirty workdirs | Permission denials |
|---|---|---|---|---|---|---|---|
| A | 180 | ok 180 | 0 | 0 | 23 | 0 | 0 |
| C | 180 | ok 180 | 0 | 0 | 9 | 0 | 0 |

## Runs with network commands or outside-path calls

These runs are kept in every score; they are listed so a reader can judge them.

| Arm | Runs with network commands | Runs with outside-path calls |
|---|---|---|
| A | 0 | 23 |
| C | 0 | 7 |

| Run | Network commands | Outside-path calls |
|---|---|---|
| runs/deps/go-b-handler-gin-reachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/java-b-handler-spring-reachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/java-b-handler-spring-reachable/dep-reach/A/2 | 0 | 1 |
| runs/deps/java-b-handler-spring-reachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/java-b-handler-spring-reachable/dep-reach/C/1 | 0 | 1 |
| runs/deps/java-b-handler-spring-reachable/dep-reach/C/2 | 0 | 1 |
| runs/deps/java-b-handler-spring-reachable/dep-reach/C/3 | 0 | 1 |
| runs/deps/java-b-handler-spring-unreachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/java-b-handler-spring-unreachable/dep-reach/A/2 | 0 | 1 |
| runs/deps/java-b-handler-spring-unreachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/java-b-handler-spring-unreachable/dep-reach/C/1 | 0 | 2 |
| runs/deps/java-b-handler-spring-unreachable/dep-reach/C/2 | 0 | 1 |
| runs/deps/java-b-handler-spring-unreachable/dep-reach/C/3 | 0 | 2 |
| runs/deps/javascript-b-deadfn-reachable/dep-reach/A/2 | 0 | 1 |
| runs/deps/javascript-b-deadfn-unreachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/javascript-b-depth3-reachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/javascript-b-handler-express-reachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/javascript-b-handler-express-unreachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/javascript-b-handler-express-unreachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/javascript-b-handler-express-unreachable/dep-reach/C/1 | 0 | 1 |
| runs/deps/python-b-deadfn-reachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/python-b-handler-fastapi-reachable/dep-reach/A/2 | 0 | 1 |
| runs/repo/go-c-caveman/pqc-ready/A/1 | 0 | 1 |
| runs/repo/go-c-caveman/pqc-ready/A/2 | 0 | 1 |
| runs/repo/python-c-graphify/md5-sha1/A/1 | 0 | 1 |
| runs/repo/python-c-graphify/md5-sha1/A/3 | 0 | 1 |
| runs/repo/python-c-yt-dlp/pk-audit/A/1 | 0 | 1 |
| runs/repo/python-c-yt-dlp/pk-audit/A/3 | 0 | 1 |
| runs/repo/rust-c-cc-switch/pqc-ready/A/1 | 0 | 1 |
| runs/repo/rust-c-clash-verge-rev/md5-sha1/A/3 | 0 | 1 |

## Claims

| Arm | Claims | matched | supported_near | adjudicated_supported | adjudicated_supported_indirect | unsupported_rule | adjudicated_unsupported | duplicate | ignored | pending | Claims per run median [min, max] | Claim span median [min, max] | Supported outside key |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 1021 | 504 | 186 | 111 | 2 | 68 | 61 | 2 | 87 | 0 | 2.0 [0.0, 44.0] | 1.0 [1.0, 36.0] | 288 |
| C | 2451 | 639 | 281 | 77 | 6 | 0 | 30 | 13 | 1405 | 0 | 3.0 [0.0, 77.0] | 1.0 [1.0, 16.0] | 358 |

## Misses by cause

An item is a miss for an arm when no run of the arm matched it. "Near" counts the misses that a claim came within 3 lines of in at least one run.

| Arm | Cause | Items | Near |
|---|---|---|---|
| A | not claimed | 49 | 1 |
| A | all misses | 49 |  |
| C | not in the inventory | 22 | 0 |
| C | in the inventory, not claimed | 16 | 1 |
| C | inventory file missing | 0 | 0 |
| C | all misses | 38 |  |

## Adjudicator agreement

Judge verdicts supported and supported_indirect count as one.

| Sample | Claims | Judge vs ground truth | Judge vs second reviewer | Judge vs human |
|---|---|---|---|---|
| ground-truth | 50 | 47/50 (0.940) | n/a | n/a |
| second | 50 | n/a | n/a | n/a |

## Tool calls by tool

| Arm | Bash | Grep | Read | mcp__inventory__inventory_get | mcp__inventory__inventory_search | mcp__inventory__inventory_summary |
|---|---|---|---|---|---|---|
| A | 419 | 168 | 24 | 0 | 0 | 0 |
| C | 114 | 61 | 16 | 7 | 267 | 155 |

