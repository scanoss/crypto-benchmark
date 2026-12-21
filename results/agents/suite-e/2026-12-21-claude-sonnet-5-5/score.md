# Suite E score

Run set `2026-12-21-claude-sonnet-5-5`: 540 runs scored, 0 run directories without run.json skipped.

Agent: claude-code 2.1.352. Model and effort: claude-sonnet-5-5.
Adjudicator: model `claude-sonnet-5-5`, effort `none`, prompt sha256 `fe7deb8bc3adc69ebf8aa28c97b4d16326f4e964cb1f3d6cf8d6ca4b96473e4e`.

Medians are over runs, with the range in brackets. Recall counts runs with expected items; claim precision counts runs with at least one supported or unsupported claim. Pooled figures add the counts of all runs first. Claim precision counts a claim an adjudicator found indirectly supported as supported; the strict figure counts it as unsupported.

## Track repo

### Question pqc-ready

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 30 | 113/141 | 0.801 | 0.760 [0.000, 1.000] | 308/328 | 0.939 | 0.991 [0.333, 1.000] | 0.915 | 6 | 0.801 | 0.933 | 1.000 [0.750, 1.000] | n/a | n/a |
| B | 30 | 105/141 | 0.745 | 0.500 [0.000, 0.960] | 282/285 | 0.989 | 1.000 [0.667, 1.000] | 0.979 | 10 | 0.745 | 0.800 | 0.875 [0.750, 1.000] | n/a | n/a |
| C | 30 | 124/141 | 0.879 | 0.833 [0.000, 1.000] | 307/318 | 0.965 | 1.000 [0.500, 1.000] | 0.956 | 7 | 0.879 | 0.867 | 1.000 [0.750, 1.000] | n/a | n/a |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.053 [0.019, 0.111] | 18.1 [6.6, 28.1] | n/a | 3.0 [1.0, 8.0] | 37204 [18159, 99187] |
| B | 0.039 [0.006, 0.168] | 11.2 [4.3, 29.4] | 108.2 [28.3, 295.9] | 3.0 [1.0, 7.0] | 15058 [5765, 63319] |
| C | 0.037 [0.014, 0.182] | 13.5 [6.7, 33.5] | 113.0 [33.7, 291.7] | 4.0 [2.0, 11.0] | 36426 [22230, 100264] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| B - A | -0.260 | -0.057 | +0.009 | +0.050 | -0.014 | -6.9 | +0.0 | -22146 |
| C - A | +0.073 | +0.078 | +0.009 | +0.026 | -0.016 | -4.6 | +1.0 | -778 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| B vs A | 1 | 1 | 3 | 3 | 4 | 0 |
| C vs A | 2 | 2 | 1 | 1 | 5 | 2 |

### Question md5-sha1

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 30 | 204/219 | 0.932 | 0.984 [0.333, 1.000] | 220/220 | 1.000 | 1.000 [1.000, 1.000] | 0.968 | 11 | 0.932 | 0.984 | 1.000 [0.833, 1.000] | 0.955 | 0.889 |
| B | 30 | 202/219 | 0.922 | 1.000 [0.500, 1.000] | 204/204 | 1.000 | 1.000 [1.000, 1.000] | 1.000 | 12 | 0.922 | 0.968 | 1.000 [0.833, 1.000] | 0.910 | 0.838 |
| C | 30 | 202/219 | 0.922 | 1.000 [0.500, 1.000] | 207/207 | 1.000 | 1.000 [1.000, 1.000] | 1.000 | 10 | 0.922 | 0.952 | 1.000 [0.833, 1.000] | 0.955 | 0.880 |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.021 [0.006, 0.170] | 9.2 [5.7, 38.9] | n/a | 3.0 [1.0, 12.0] | 24464 [12411, 145929] |
| B | 0.012 [0.007, 0.067] | 6.5 [4.1, 25.2] | 118.3 [28.1, 284.2] | 3.0 [2.0, 5.0] | 9934 [7180, 17561] |
| C | 0.017 [0.006, 0.062] | 8.3 [4.2, 22.8] | 115.4 [30.3, 282.8] | 3.5 [2.0, 7.0] | 23187 [15998, 41551] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| B - A | +0.016 | -0.009 | +0.000 | +0.000 | -0.009 | -2.6 | +0.0 | -14530 |
| C - A | +0.016 | -0.009 | +0.000 | +0.000 | -0.003 | -0.8 | +0.5 | -1276 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| B vs A | 1 | 4 | 1 | 0 | 6 | 0 |
| C vs A | 1 | 4 | 1 | 0 | 7 | 0 |

### Question pk-audit

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 30 | 168/270 | 0.622 | 0.553 [0.000, 1.000] | 286/310 | 0.923 | 1.000 [0.167, 1.000] | 0.923 | 2 | 0.633 | 0.569 | 0.500 [0.000, 1.000] | 0.898 | 0.489 |
| B | 30 | 202/270 | 0.748 | 0.684 [0.000, 1.000] | 363/383 | 0.948 | 1.000 [0.500, 1.000] | 0.940 | 3 | 0.756 | 0.706 | 0.750 [0.000, 1.000] | 0.891 | 0.678 |
| C | 30 | 198/270 | 0.733 | 0.684 [0.000, 1.000] | 328/357 | 0.919 | 1.000 [0.500, 1.000] | 0.910 | 3 | 0.737 | 0.608 | 0.750 [0.000, 1.000] | 0.909 | 0.667 |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.059 [0.028, 0.158] | 19.5 [11.2, 35.3] | n/a | 3.5 [2.0, 10.0] | 40174 [22941, 166987] |
| B | 0.034 [0.008, 0.148] | 14.3 [6.3, 35.2] | 110.4 [30.3, 298.1] | 3.0 [1.0, 7.0] | 13550 [6138, 57706] |
| C | 0.041 [0.016, 0.162] | 15.4 [9.5, 38.0] | 111.1 [35.6, 297.8] | 4.0 [2.0, 6.0] | 32754 [22098, 81782] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| B - A | +0.131 | +0.126 | +0.000 | +0.025 | -0.024 | -5.2 | -0.5 | -26625 |
| C - A | +0.131 | +0.111 | +0.000 | -0.004 | -0.017 | -4.1 | +0.5 | -7420 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| B vs A | 3 | 3 | 1 | 3 | 4 | 2 |
| C vs A | 4 | 2 | 1 | 2 | 4 | 3 |

### All questions of track repo

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 90 | 485/630 | 0.770 | 0.800 [0.000, 1.000] | 814/858 | 0.949 | 1.000 [0.167, 1.000] | 0.931 | 19 | 0.775 | 0.814 | 1.000 [0.000, 1.000] | 0.936 | 0.707 |
| B | 90 | 509/630 | 0.808 | 0.757 [0.000, 1.000] | 849/872 | 0.974 | 1.000 [0.500, 1.000] | 0.967 | 25 | 0.811 | 0.845 | 1.000 [0.000, 1.000] | 0.902 | 0.765 |
| C | 90 | 524/630 | 0.832 | 0.839 [0.000, 1.000] | 842/882 | 0.955 | 1.000 [0.500, 1.000] | 0.948 | 20 | 0.833 | 0.806 | 1.000 [0.000, 1.000] | 0.937 | 0.783 |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.045 [0.006, 0.170] | 15.1 [5.7, 38.9] | n/a | 3.0 [1.0, 12.0] | 32346 [12411, 166987] |
| B | 0.024 [0.006, 0.168] | 10.5 [4.1, 35.2] | 113.9 [28.1, 298.1] | 3.0 [1.0, 7.0] | 13074 [5765, 63319] |
| C | 0.034 [0.006, 0.182] | 12.8 [4.2, 38.0] | 113.6 [30.3, 297.8] | 4.0 [2.0, 11.0] | 30142 [15998, 100264] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| B - A | -0.043 | +0.038 | +0.000 | +0.025 | -0.021 | -4.5 | +0.0 | -19272 |
| C - A | +0.039 | +0.062 | +0.000 | +0.006 | -0.011 | -2.2 | +1.0 | -2204 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| B vs A | 5 | 8 | 5 | 6 | 14 | 2 |
| C vs A | 7 | 8 | 3 | 3 | 16 | 5 |

## Track deps

### Question dep-reach

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 90 | 114/132 | 0.864 | 1.000 [0.000, 1.000] | 116/122 | 0.951 | 1.000 [0.000, 1.000] | 0.951 | 0 | 0.864 | n/a | n/a | 0.982 | 0.848 |
| B | 90 | 132/132 | 1.000 | 1.000 [1.000, 1.000] | 132/132 | 1.000 | 1.000 [1.000, 1.000] | 1.000 | 0 | 1.000 | n/a | n/a | 1.000 | 1.000 |
| C | 90 | 131/132 | 0.992 | 1.000 [0.000, 1.000] | 131/132 | 0.992 | 1.000 [0.000, 1.000] | 0.992 | 0 | 0.992 | n/a | n/a | 1.000 | 0.992 |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.027 [0.017, 0.157] | 12.3 [6.4, 44.1] | n/a | 7.0 [2.0, 17.0] | 28753 [21101, 167163] |
| B | 0.015 [0.009, 0.255] | 7.1 [4.0, 51.4] | 21.1 [7.7, 1742.0] | 2.0 [1.0, 7.0] | 7366 [6199, 92244] |
| C | 0.026 [0.006, 0.261] | 12.5 [5.2, 59.8] | 28.3 [8.6, 1747.9] | 4.0 [1.0, 13.0] | 40498 [14689, 201848] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| B - A | +0.000 | +0.136 | +0.000 | +0.049 | -0.013 | -5.2 | -5.0 | -21387 |
| C - A | +0.000 | +0.129 | +0.000 | +0.042 | -0.002 | +0.2 | -3.0 | +11744 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| B vs A | 4 | 26 | 0 | 2 | 28 | 0 |
| C vs A | 4 | 26 | 0 | 2 | 28 | 0 |

### All questions of track deps

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 90 | 114/132 | 0.864 | 1.000 [0.000, 1.000] | 116/122 | 0.951 | 1.000 [0.000, 1.000] | 0.951 | 0 | 0.864 | n/a | n/a | 0.982 | 0.848 |
| B | 90 | 132/132 | 1.000 | 1.000 [1.000, 1.000] | 132/132 | 1.000 | 1.000 [1.000, 1.000] | 1.000 | 0 | 1.000 | n/a | n/a | 1.000 | 1.000 |
| C | 90 | 131/132 | 0.992 | 1.000 [0.000, 1.000] | 131/132 | 0.992 | 1.000 [0.000, 1.000] | 0.992 | 0 | 0.992 | n/a | n/a | 1.000 | 0.992 |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.027 [0.017, 0.157] | 12.3 [6.4, 44.1] | n/a | 7.0 [2.0, 17.0] | 28753 [21101, 167163] |
| B | 0.015 [0.009, 0.255] | 7.1 [4.0, 51.4] | 21.1 [7.7, 1742.0] | 2.0 [1.0, 7.0] | 7366 [6199, 92244] |
| C | 0.026 [0.006, 0.261] | 12.5 [5.2, 59.8] | 28.3 [8.6, 1747.9] | 4.0 [1.0, 13.0] | 40498 [14689, 201848] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| B - A | +0.000 | +0.136 | +0.000 | +0.049 | -0.013 | -5.2 | -5.0 | -21387 |
| C - A | +0.000 | +0.129 | +0.000 | +0.042 | -0.002 | +0.2 | -3.0 | +11744 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| B vs A | 4 | 26 | 0 | 2 | 28 | 0 |
| C vs A | 4 | 26 | 0 | 2 | 28 | 0 |

Pairs: right pairs over scored pairs, per arm and repetition. False reachable: unreachable assets claimed reachable.

| Arm | Pairs right | Share | False reachable | Share |
|---|---|---|---|---|
| A | 36/45 | 0.800 | 2/81 | 0.025 |
| B | 45/45 | 1.000 | 0/81 | 0.000 |
| C | 45/45 | 1.000 | 0/81 | 0.000 |

## Run health

| Arm | Runs | By status | no_answer_block | Network commands | Outside-path calls | Dirty workdirs | Permission denials |
|---|---|---|---|---|---|---|---|
| A | 180 | ok 180 | 0 | 0 | 14 | 0 | 122 |
| B | 180 | ok 180 | 0 | 0 | 0 | 0 | 0 |
| C | 180 | ok 180 | 0 | 0 | 17 | 0 | 58 |

## Runs with network commands or outside-path calls

These runs are kept in every score; they are listed so a reader can judge them.

| Arm | Runs with network commands | Runs with outside-path calls |
|---|---|---|
| A | 0 | 14 |
| B | 0 | 0 |
| C | 0 | 10 |

| Run | Network commands | Outside-path calls |
|---|---|---|
| runs/deps/go-b-handler-gin-reachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/go-b-handler-gin-reachable/dep-reach/A/2 | 0 | 1 |
| runs/deps/go-b-handler-gin-reachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/go-b-handler-gin-unreachable/dep-reach/A/2 | 0 | 1 |
| runs/deps/java-b-handler-spring-reachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/java-b-handler-spring-reachable/dep-reach/C/1 | 0 | 2 |
| runs/deps/java-b-handler-spring-reachable/dep-reach/C/2 | 0 | 2 |
| runs/deps/java-b-handler-spring-reachable/dep-reach/C/3 | 0 | 2 |
| runs/deps/java-b-handler-spring-unreachable/dep-reach/C/1 | 0 | 2 |
| runs/deps/java-b-handler-spring-unreachable/dep-reach/C/2 | 0 | 3 |
| runs/deps/java-b-handler-spring-unreachable/dep-reach/C/3 | 0 | 2 |
| runs/deps/python-b-deadfn-reachable/dep-reach/C/1 | 0 | 1 |
| runs/deps/python-b-deadfn-unreachable/dep-reach/C/1 | 0 | 1 |
| runs/deps/python-b-depth3-unreachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/rust-b-depth3-reachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/rust-b-handler-actix-reachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/rust-b-handler-actix-reachable/dep-reach/A/2 | 0 | 1 |
| runs/deps/rust-b-handler-actix-reachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/rust-b-handler-actix-unreachable/dep-reach/A/2 | 0 | 1 |
| runs/deps/rust-b-handler-actix-unreachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/rust-b-handler-actix-unreachable/dep-reach/C/2 | 0 | 1 |
| runs/repo/python-c-graphify/md5-sha1/A/3 | 0 | 1 |
| runs/repo/python-c-yt-dlp/md5-sha1/A/3 | 0 | 1 |
| runs/repo/python-c-yt-dlp/pqc-ready/C/1 | 0 | 1 |

## Claims

| Arm | Claims | matched | supported_near | adjudicated_supported | adjudicated_supported_indirect | unsupported_rule | adjudicated_unsupported | duplicate | ignored | pending | Claims per run median [min, max] | Claim span median [min, max] | Supported outside key |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 1056 | 599 | 231 | 85 | 15 | 8 | 42 | 2 | 74 | 0 | 2.0 [0.0, 54.0] | 1.0 [1.0, 36.0] | 326 |
| B | 2376 | 641 | 287 | 47 | 6 | 0 | 23 | 11 | 1361 | 0 | 3.0 [0.0, 70.0] | 1.0 [1.0, 16.0] | 325 |
| C | 2435 | 655 | 251 | 61 | 6 | 1 | 40 | 12 | 1409 | 0 | 3.0 [0.0, 71.0] | 1.0 [1.0, 16.0] | 309 |

## Misses by cause

An item is a miss for an arm when no run of the arm matched it. "Near" counts the misses that a claim came within 3 lines of in at least one run.

| Arm | Cause | Items | Near |
|---|---|---|---|
| A | not claimed | 26 | 0 |
| A | all misses | 26 |  |
| B | not in the inventory | 25 | 0 |
| B | in the inventory, not claimed | 7 | 0 |
| B | inventory file missing | 0 | 0 |
| B | all misses | 32 |  |
| C | not in the inventory | 17 | 0 |
| C | in the inventory, not claimed | 5 | 0 |
| C | inventory file missing | 0 | 0 |
| C | all misses | 22 |  |

## Adjudicator agreement

Judge verdicts supported and supported_indirect count as one.

| Sample | Claims | Judge vs ground truth | Judge vs second reviewer | Judge vs human |
|---|---|---|---|---|
| ground-truth | 50 | 45/50 (0.900) | n/a | n/a |
| second | 50 | n/a | 28/50 (0.560) | n/a |

## Tool calls by tool

| Arm | Bash | Glob | Grep | Read | mcp__inventory__inventory_get | mcp__inventory__inventory_search | mcp__inventory__inventory_summary |
|---|---|---|---|---|---|---|---|
| A | 146 | 130 | 240 | 506 | 0 | 0 | 0 |
| B | 0 | 0 | 0 | 0 | 16 | 314 | 132 |
| C | 63 | 31 | 98 | 146 | 3 | 267 | 136 |

