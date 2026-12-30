# Suite E score

Run set `2026-12-30-v1.11.1-claude-sonnet-5-5`: 540 runs scored, 0 run directories without run.json skipped.

Agent: claude-code 2.1.352. Model and effort: claude-sonnet-5-5.
Adjudicator: model `claude-sonnet-5-5`, effort `none`, prompt sha256 `fe7deb8bc3adc69ebf8aa28c97b4d16326f4e964cb1f3d6cf8d6ca4b96473e4e`.

Medians are over runs, with the range in brackets. Recall counts runs with expected items; claim precision counts runs with at least one supported or unsupported claim. Pooled figures add the counts of all runs first. Claim precision counts a claim an adjudicator found indirectly supported as supported; the strict figure counts it as unsupported.

## Track repo

### Question pqc-ready

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 30 | 125/141 | 0.887 | 0.800 [0.000, 1.000] | 322/341 | 0.944 | 1.000 [0.400, 1.000] | 0.944 | 4 | 0.887 | 1.000 | 1.000 [1.000, 1.000] | n/a | n/a |
| B | 30 | 108/141 | 0.766 | 0.500 [0.000, 0.960] | 273/276 | 0.989 | 1.000 [0.895, 1.000] | 0.978 | 9 | 0.766 | 0.800 | 0.875 [0.750, 1.000] | n/a | n/a |
| C | 30 | 121/141 | 0.858 | 0.833 [0.000, 1.000] | 246/248 | 0.992 | 1.000 [0.500, 1.000] | 0.980 | 7 | 0.858 | 0.867 | 1.000 [0.750, 1.000] | n/a | n/a |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.058 [0.021, 0.121] | 18.0 [9.6, 30.0] | n/a | 4.0 [2.0, 10.0] | 39134 [21827, 106970] |
| B | 0.058 [0.007, 0.179] | 11.4 [4.8, 30.7] | 35.0 [14.8, 146.6] | 3.5 [1.0, 7.0] | 19392 [5868, 81528] |
| C | 0.032 [0.013, 0.174] | 13.3 [6.1, 27.0] | 37.6 [19.9, 145.0] | 3.5 [2.0, 9.0] | 32430 [19643, 89472] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| B - A | -0.300 | -0.121 | +0.000 | +0.045 | -0.001 | -6.6 | -0.5 | -19743 |
| C - A | +0.033 | -0.028 | +0.000 | +0.048 | -0.026 | -4.7 | -0.5 | -6704 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| B vs A | 0 | 2 | 3 | 3 | 3 | 1 |
| C vs A | 1 | 2 | 2 | 3 | 5 | 0 |

### Question md5-sha1

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 30 | 199/219 | 0.909 | 0.952 [0.333, 1.000] | 219/219 | 1.000 | 1.000 [1.000, 1.000] | 0.982 | 11 | 0.909 | 0.952 | 1.000 [0.833, 1.000] | 0.954 | 0.866 |
| B | 30 | 213/219 | 0.973 | 1.000 [0.500, 1.000] | 213/213 | 1.000 | 1.000 [1.000, 1.000] | 1.000 | 12 | 0.973 | 1.000 | 1.000 [1.000, 1.000] | 0.986 | 0.958 |
| C | 30 | 214/219 | 0.977 | 1.000 [0.500, 1.000] | 214/214 | 1.000 | 1.000 [1.000, 1.000] | 1.000 | 12 | 0.977 | 1.000 | 1.000 [1.000, 1.000] | 0.991 | 0.968 |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.022 [0.007, 0.125] | 10.1 [5.4, 45.3] | n/a | 3.0 [1.0, 17.0] | 21844 [12478, 68857] |
| B | 0.013 [0.008, 0.077] | 7.2 [4.3, 21.9] | 35.6 [14.5, 137.7] | 2.5 [2.0, 6.0] | 9181 [6659, 37014] |
| C | 0.017 [0.006, 0.070] | 8.3 [4.8, 22.7] | 35.9 [15.1, 141.8] | 3.0 [2.0, 7.0] | 23286 [15464, 49785] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| B - A | +0.048 | +0.064 | +0.000 | +0.000 | -0.009 | -2.9 | -0.5 | -12664 |
| C - A | +0.048 | +0.068 | +0.000 | +0.000 | -0.006 | -1.7 | +0.0 | +1442 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| B vs A | 2 | 4 | 0 | 0 | 6 | 0 |
| C vs A | 2 | 4 | 0 | 0 | 6 | 0 |

### Question pk-audit

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 30 | 143/270 | 0.530 | 0.511 [0.000, 1.000] | 257/283 | 0.908 | 0.952 [0.333, 1.000] | 0.908 | 3 | 0.530 | 0.451 | 0.500 [0.000, 1.000] | 0.949 | 0.417 |
| B | 30 | 219/270 | 0.811 | 0.769 [0.000, 1.000] | 378/397 | 0.952 | 1.000 [0.636, 1.000] | 0.947 | 3 | 0.811 | 0.961 | 1.000 [0.750, 1.000] | 0.840 | 0.672 |
| C | 30 | 209/270 | 0.774 | 0.737 [0.000, 1.000] | 325/349 | 0.931 | 1.000 [0.636, 1.000] | 0.923 | 4 | 0.778 | 0.980 | 1.000 [0.750, 1.000] | 0.889 | 0.667 |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.066 [0.025, 0.172] | 20.9 [11.4, 31.7] | n/a | 4.0 [1.0, 9.0] | 46812 [19885, 170427] |
| B | 0.041 [0.008, 0.174] | 14.2 [5.5, 31.9] | 38.4 [18.6, 150.1] | 4.0 [1.0, 8.0] | 14792 [6134, 72060] |
| C | 0.037 [0.013, 0.167] | 15.9 [8.5, 30.7] | 37.1 [22.4, 148.6] | 4.0 [2.0, 7.0] | 29052 [21999, 85071] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| B - A | +0.259 | +0.281 | +0.048 | +0.044 | -0.025 | -6.6 | +0.0 | -32021 |
| C - A | +0.226 | +0.244 | +0.048 | +0.023 | -0.029 | -5.0 | +0.0 | -17760 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| B vs A | 4 | 2 | 1 | 4 | 3 | 2 |
| C vs A | 4 | 3 | 0 | 4 | 3 | 2 |

### All questions of track repo

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 90 | 467/630 | 0.741 | 0.780 [0.000, 1.000] | 798/843 | 0.947 | 1.000 [0.333, 1.000] | 0.942 | 18 | 0.741 | 0.760 | 1.000 [0.000, 1.000] | 0.953 | 0.662 |
| B | 90 | 540/630 | 0.857 | 0.840 [0.000, 1.000] | 864/886 | 0.975 | 1.000 [0.636, 1.000] | 0.970 | 24 | 0.857 | 0.961 | 1.000 [0.750, 1.000] | 0.927 | 0.828 |
| C | 90 | 544/630 | 0.863 | 0.960 [0.000, 1.000] | 785/811 | 0.968 | 1.000 [0.500, 1.000] | 0.961 | 23 | 0.865 | 0.977 | 1.000 [0.750, 1.000] | 0.951 | 0.831 |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.046 [0.007, 0.172] | 16.7 [5.4, 45.3] | n/a | 3.0 [1.0, 17.0] | 33972 [12478, 170427] |
| B | 0.031 [0.007, 0.179] | 10.9 [4.3, 31.9] | 35.8 [14.5, 150.1] | 3.0 [1.0, 8.0] | 14716 [5868, 81528] |
| C | 0.029 [0.006, 0.174] | 13.2 [4.8, 30.7] | 36.8 [15.1, 148.6] | 3.0 [2.0, 9.0] | 25355 [15464, 89472] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| B - A | +0.060 | +0.116 | +0.000 | +0.029 | -0.015 | -5.9 | +0.0 | -19255 |
| C - A | +0.180 | +0.122 | +0.000 | +0.021 | -0.017 | -3.5 | +0.0 | -8616 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| B vs A | 6 | 8 | 4 | 7 | 12 | 3 |
| C vs A | 7 | 9 | 2 | 7 | 14 | 2 |

## Track deps

### Question dep-reach

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 90 | 104/132 | 0.788 | 1.000 [0.000, 1.000] | 104/120 | 0.867 | 1.000 [0.000, 1.000] | 0.867 | 0 | 0.788 | n/a | n/a | 0.990 | 0.780 |
| B | 90 | 83/132 | 0.629 | 1.000 [0.000, 1.000] | 83/83 | 1.000 | 1.000 [1.000, 1.000] | 1.000 | 36 | 0.629 | n/a | n/a | 1.000 | 0.629 |
| C | 90 | 118/132 | 0.894 | 1.000 [0.000, 1.000] | 119/124 | 0.960 | 1.000 [0.000, 1.000] | 0.960 | 9 | 0.902 | n/a | n/a | 1.000 | 0.894 |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.029 [0.013, 0.172] | 11.9 [6.6, 41.4] | n/a | 7.0 [2.0, 17.0] | 31071 [21171, 196672] |
| B | 0.012 [0.006, 1.017] | 6.3 [2.9, 163.4] | 9.1 [4.3, 165.4] | 2.0 [1.0, 18.0] | 7262 [5840, 513682] |
| C | 0.025 [0.007, 0.233] | 12.2 [5.0, 50.7] | 15.7 [8.0, 67.7] | 6.0 [2.0, 15.0] | 39524 [14546, 210730] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| B - A | +0.000 | -0.159 | +0.000 | +0.133 | -0.018 | -5.7 | -5.0 | -23808 |
| C - A | +0.000 | +0.106 | +0.000 | +0.093 | -0.005 | +0.2 | -1.0 | +8452 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| B vs A | 5 | 13 | 12 | 4 | 14 | 0 |
| C vs A | 5 | 22 | 3 | 4 | 24 | 0 |

### All questions of track deps

| Arm | Runs | Found/expected | Recall pooled | Recall median [min, max] | Supported/scored | Precision pooled | Precision median [min, max] | Strict precision pooled | Runs without claims | Near recall pooled | Files recall pooled | Files recall median [min, max] | Verdict accuracy, matched | Verdict accuracy, all labelled |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 90 | 104/132 | 0.788 | 1.000 [0.000, 1.000] | 104/120 | 0.867 | 1.000 [0.000, 1.000] | 0.867 | 0 | 0.788 | n/a | n/a | 0.990 | 0.780 |
| B | 90 | 83/132 | 0.629 | 1.000 [0.000, 1.000] | 83/83 | 1.000 | 1.000 [1.000, 1.000] | 1.000 | 36 | 0.629 | n/a | n/a | 1.000 | 0.629 |
| C | 90 | 118/132 | 0.894 | 1.000 [0.000, 1.000] | 119/124 | 0.960 | 1.000 [0.000, 1.000] | 0.960 | 9 | 0.902 | n/a | n/a | 1.000 | 0.894 |

| Arm | Cost USD | Seconds | Seconds + scan | Tool calls | Tokens |
|---|---|---|---|---|---|
| A | 0.029 [0.013, 0.172] | 11.9 [6.6, 41.4] | n/a | 7.0 [2.0, 17.0] | 31071 [21171, 196672] |
| B | 0.012 [0.006, 1.017] | 6.3 [2.9, 163.4] | 9.1 [4.3, 165.4] | 2.0 [1.0, 18.0] | 7262 [5840, 513682] |
| C | 0.025 [0.007, 0.233] | 12.2 [5.0, 50.7] | 15.7 [8.0, 67.7] | 6.0 [2.0, 15.0] | 39524 [14546, 210730] |

| Difference | recall (median) | recall (pooled) | claim precision (median) | claim precision (pooled) | cost USD (median) | seconds (median) | tool calls (median) | tokens (median) |
|---|---|---|---|---|---|---|---|---|
| B - A | +0.000 | -0.159 | +0.000 | +0.133 | -0.018 | -5.7 | -5.0 | -23808 |
| C - A | +0.000 | +0.106 | +0.000 | +0.093 | -0.005 | +0.2 | -1.0 | +8452 |

Paired view over entry and question cells (a cell is the median of its repetitions; no significance test):

| Arms | Recall higher | equal | lower | Precision higher | equal | lower |
|---|---|---|---|---|---|---|
| B vs A | 5 | 13 | 12 | 4 | 14 | 0 |
| C vs A | 5 | 22 | 3 | 4 | 24 | 0 |

Pairs: right pairs over scored pairs, per arm and repetition. False reachable: unreachable assets claimed reachable.

| Arm | Pairs right | Share | False reachable | Share |
|---|---|---|---|---|
| A | 37/45 | 0.822 | 1/81 | 0.012 |
| B | 27/45 | 0.600 | 0/81 | 0.000 |
| C | 40/45 | 0.889 | 0/81 | 0.000 |

## Run health

| Arm | Runs | By status | no_answer_block | Network commands | Outside-path calls | Dirty workdirs | Permission denials |
|---|---|---|---|---|---|---|---|
| A | 180 | ok 180 | 0 | 0 | 23 | 0 | 129 |
| B | 180 | ok 180 | 0 | 0 | 0 | 0 | 0 |
| C | 180 | ok 180 | 0 | 0 | 17 | 0 | 61 |

## Runs with network commands or outside-path calls

These runs are kept in every score; they are listed so a reader can judge them.

| Arm | Runs with network commands | Runs with outside-path calls |
|---|---|---|
| A | 0 | 21 |
| B | 0 | 0 |
| C | 0 | 13 |

| Run | Network commands | Outside-path calls |
|---|---|---|
| runs/deps/go-b-handler-gin-reachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/go-b-handler-gin-reachable/dep-reach/A/2 | 0 | 1 |
| runs/deps/go-b-handler-gin-reachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/go-b-handler-gin-reachable/dep-reach/C/1 | 0 | 1 |
| runs/deps/go-b-handler-gin-reachable/dep-reach/C/2 | 0 | 1 |
| runs/deps/go-b-handler-gin-reachable/dep-reach/C/3 | 0 | 4 |
| runs/deps/go-b-handler-gin-unreachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/go-b-handler-gin-unreachable/dep-reach/A/2 | 0 | 1 |
| runs/deps/go-b-handler-gin-unreachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/go-b-handler-gin-unreachable/dep-reach/C/1 | 0 | 1 |
| runs/deps/go-b-handler-gin-unreachable/dep-reach/C/2 | 0 | 1 |
| runs/deps/go-b-handler-gin-unreachable/dep-reach/C/3 | 0 | 1 |
| runs/deps/java-b-handler-spring-reachable/dep-reach/A/3 | 0 | 2 |
| runs/deps/java-b-handler-spring-reachable/dep-reach/C/1 | 0 | 1 |
| runs/deps/java-b-handler-spring-reachable/dep-reach/C/2 | 0 | 1 |
| runs/deps/java-b-handler-spring-reachable/dep-reach/C/3 | 0 | 1 |
| runs/deps/java-b-handler-spring-unreachable/dep-reach/A/2 | 0 | 1 |
| runs/deps/java-b-handler-spring-unreachable/dep-reach/C/1 | 0 | 1 |
| runs/deps/java-b-handler-spring-unreachable/dep-reach/C/2 | 0 | 1 |
| runs/deps/java-b-handler-spring-unreachable/dep-reach/C/3 | 0 | 2 |
| runs/deps/python-b-depth3-unreachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/rust-b-deadfn-reachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/rust-b-deadfn-reachable/dep-reach/A/2 | 0 | 1 |
| runs/deps/rust-b-deadfn-reachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/rust-b-depth3-reachable/dep-reach/A/2 | 0 | 2 |
| runs/deps/rust-b-depth3-unreachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/rust-b-handler-actix-reachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/rust-b-handler-actix-reachable/dep-reach/A/2 | 0 | 1 |
| runs/deps/rust-b-handler-actix-reachable/dep-reach/A/3 | 0 | 1 |
| runs/deps/rust-b-handler-actix-unreachable/dep-reach/A/1 | 0 | 1 |
| runs/deps/rust-b-handler-actix-unreachable/dep-reach/A/2 | 0 | 1 |
| runs/deps/rust-b-handler-actix-unreachable/dep-reach/A/3 | 0 | 1 |
| runs/repo/go-c-caveman/pk-audit/A/3 | 0 | 1 |
| runs/repo/go-c-ollama/pqc-ready/C/2 | 0 | 1 |

## Claims

| Arm | Claims | matched | supported_near | adjudicated_supported | adjudicated_supported_indirect | unsupported_rule | adjudicated_unsupported | duplicate | ignored | pending | Claims per run median [min, max] | Claim span median [min, max] | Supported outside key |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| A | 1076 | 571 | 221 | 106 | 4 | 17 | 44 | 3 | 110 | 0 | 2.0 [0.0, 57.0] | 1.0 [1.0, 36.0] | 331 |
| B | 2545 | 623 | 262 | 57 | 5 | 0 | 22 | 0 | 1576 | 0 | 2.0 [0.0, 365.0] | 1.0 [1.0, 14.0] | 316 |
| C | 1641 | 662 | 182 | 54 | 6 | 5 | 26 | 4 | 702 | 0 | 3.0 [0.0, 62.0] | 1.0 [1.0, 13.0] | 226 |

## Misses by cause

An item is a miss for an arm when no run of the arm matched it. "Near" counts the misses that a claim came within 3 lines of in at least one run.

| Arm | Cause | Items | Near |
|---|---|---|---|
| A | not claimed | 49 | 0 |
| A | all misses | 49 |  |
| B | not in the inventory | 30 | 0 |
| B | in the inventory, not claimed | 9 | 0 |
| B | inventory file missing | 0 | 0 |
| B | all misses | 39 |  |
| C | not in the inventory | 12 | 0 |
| C | in the inventory, not claimed | 10 | 1 |
| C | inventory file missing | 0 | 0 |
| C | all misses | 22 |  |

## Adjudicator agreement

Judge verdicts supported and supported_indirect count as one.

| Sample | Claims | Judge vs ground truth | Judge vs second reviewer | Judge vs human |
|---|---|---|---|---|
| ground-truth | 50 | 47/50 (0.940) | n/a | n/a |
| second | 50 | n/a | 36/50 (0.720) | n/a |

## Tool calls by tool

| Arm | Bash | Glob | Grep | Read | mcp__inventory__inventory_get | mcp__inventory__inventory_search | mcp__inventory__inventory_summary |
|---|---|---|---|---|---|---|---|
| A | 170 | 117 | 258 | 483 | 0 | 0 | 0 |
| B | 0 | 0 | 0 | 0 | 14 | 380 | 142 |
| C | 94 | 34 | 94 | 196 | 4 | 299 | 150 |

