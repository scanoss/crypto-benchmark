# Real dependency diagnostics

Each opportunity is one site in one session. Exact matches include either verdict. Verdict columns require both location and verdict. Times exclude scans. Resource cells show the median [minimum, maximum].

## First score · five repetitions

| Arm | Runs | Exact | Exact + verdict | Supported claims | USD | Seconds | Calls |
|---|---:|---:|---:|---:|---:|---:|---:|
| A | 45 | 808/1335 (60.5%) | 658/1335 (49.3%) | 2539/2850 (89.1%) | 0.425 [0.211, 1.651] | 136.1 [53.7, 504.3] | 16 [9, 43] |
| B | 45 | 338/1335 (25.3%) | 279/1335 (20.9%) | 922/1311 (70.3%) | 0.259 [0.003, 0.850] | 37.1 [4.0, 179.6] | 8 [1, 17] |
| C | 45 | 639/1335 (47.9%) | 485/1335 (36.3%) | 2010/2466 (81.5%) | 0.390 [0.107, 1.318] | 79.2 [34.0, 340.7] | 12 [6, 26] |

Differences in percentage points and differences of medians.

| Arms | Exact | Exact + verdict | Precision | USD | Seconds | Calls |
|---|---:|---:|---:|---:|---:|---:|
| C − A | -12.7 | -13.0 | -7.6 | -0.035 | -56.9 | -4 |

Descriptive checks in percentage points. The mean gives each application equal weight. Each repetition pools its sites across applications in the same comparison. These repeated measurements share sites and are not independent samples.

| Arms | Measure | Apps higher | Tied | Lower | Mean across apps | By repetition |
|---|---:|---:|---:|---:|---:|---:|
| C − A | Exact | 1 | 0 | 8 | -10.6 | -16.1, -3.0, -8.6, -24.3, -11.2 |
| C − A | Exact + verdict | 1 | 0 | 8 | -11.4 | -19.1, -4.9, -12.4, -15.7, -12.7 |

A named match requires the same component, file and algorithm family. The last column counts named matches whose cited lines missed the call.

| Arm | Named | Named + verdict | Named only, lines missed |
|---|---:|---:|---:|
| A | 826/1335 (61.9%) | 675/1335 (50.6%) | 18 |
| B | 346/1335 (25.9%) | 281/1335 (21.0%) | 8 |
| C | 654/1335 (49.0%) | 495/1335 (37.1%) | 15 |

The last result event records how each session ended. The client reports a separate cost from the estimate based on the versioned price table. The budget comes from each recorded command.

| Arm | Successful end_turn | USD 10 budget | Highest client-reported USD |
|---|---:|---:|---:|
| A | 45/45 | 45/45 | 1.651 |
| B | 45/45 | 45/45 | 0.850 |
| C | 45/45 | 45/45 | 1.318 |

| Arm | No claims block | Undefined precision | Unlocated | Ignored | Inventory first | Inventory replies / calls | Replies saved to disk |
|---|---:|---:|---:|---:|---:|---:|---:|
| A | 0 | 0 | 0 | 662 | 0 | 0/0 | 0 |
| B | 0 | 5 | 237 | 1257 | 45 | 334/334 | 20 |
| C | 1 | 1 | 210 | 1704 | 45 | 268/268 | 33 |

Exploratory breakdown. Non-inventory calls include shell commands that process inventory files. The last column conditions on finding the cited file. Unlocated claims remain unsupported in the score.

| Arm | Non-inventory calls | Unlocated claims | Located, unsupported | Supported / located |
|---|---:|---:|---:|---:|
| A | 16 [9, 43] | 0 | 311 | 2539/2850 (89.1%) |
| B | 0 [0, 0] | 237 | 152 | 922/1074 (85.8%) |
| C | 7 [0, 21] | 210 | 246 | 2010/2256 (89.1%) |

Tool counts include attempts. The next table checks non-inventory replies for an error flag. Unknown tools are a subset of errors. Network and path flags are pattern matches in arguments. They do not establish that a command accessed an external resource.

| Arm | Non-error / other attempts | Errors | Unknown tool | Median non-error | Network flags | Path flags |
|---|---:|---:|---:|---:|---:|---:|
| A | 804/809 | 5 | 2 | 15 | 6 | 197 |
| B | — | 0 | 0 | 0 | 0 | 0 |
| C | 345/349 | 4 | 0 | 7 | 6 | 95 |

Unlocated claim subsets overlap. An inventory overlap alone earns no credit.

| Arm | Unlocated | Unresolved component | Invalid span | Inventory overlap |
|---|---:|---:|---:|---:|
| A | 0 | 0 | 0 | 0 |
| B | 237 | 160 | 2 | 236 |
| C | 210 | 141 | 2 | 210 |

| Application | A unlocated | B unlocated | C unlocated | A replies on disk | B replies on disk | C replies on disk |
|---|---:|---:|---:|---:|---:|---:|
| go-r-gitea | 0 | 35 | 119 | 0 | 6 | 10 |
| go-r-memos | 0 | 25 | 0 | 0 | 0 | 0 |
| go-r-open-code-review | 0 | 0 | 0 | 0 | 0 | 0 |
| go-r-prometheus | 0 | 24 | 22 | 0 | 0 | 1 |
| go-r-rclone | 0 | 70 | 0 | 0 | 0 | 0 |
| java-r-conductor | 0 | 0 | 0 | 0 | 0 | 0 |
| java-r-halo | 0 | 0 | 0 | 0 | 9 | 20 |
| python-r-moneyprinterturbo | 0 | 49 | 0 | 0 | 5 | 2 |
| python-r-strix | 0 | 34 | 69 | 0 | 0 | 0 |

Out-of-scope claims remain outside the precision denominator. Each fraction counts ignored claims over every claim in the answer blocks.

| Application | A ignored / all | B ignored / all | C ignored / all |
|---|---:|---:|---:|
| go-r-gitea | 240/1000 (24.0%) | 320/731 (43.8%) | 431/1163 (37.1%) |
| go-r-memos | 104/255 (40.8%) | 0/25 (0.0%) | 110/240 (45.8%) |
| go-r-open-code-review | 27/82 (32.9%) | 51/83 (61.4%) | 65/110 (59.1%) |
| go-r-prometheus | 92/374 (24.6%) | 392/677 (57.9%) | 371/649 (57.2%) |
| go-r-rclone | 171/869 (19.7%) | 0/70 (0.0%) | 160/685 (23.4%) |
| java-r-conductor | 2/257 (0.8%) | n/a | 3/97 (3.1%) |
| java-r-halo | 5/162 (3.1%) | 277/331 (83.7%) | 350/449 (78.0%) |
| python-r-moneyprinterturbo | 12/232 (5.2%) | 127/346 (36.7%) | 98/340 (28.8%) |
| python-r-strix | 9/281 (3.2%) | 90/305 (29.5%) | 116/437 (26.5%) |

Matching inventory records in structured search pages or individual replies. The other column includes records saved to disk, which a later command could still read. Rows group opportunities by the inventory verdict. Query choice and answer quality can be related.

| Arm | Inventory | Inline / available | Exact inline | With verdict | Exact other | With verdict |
|---|---:|---:|---:|---:|---:|---:|
| B | all | 432/530 (81.5%) | 338/432 (78.2%) | 279/432 (64.6%) | 0/98 (0.0%) | 0/98 (0.0%) |
| B | correct | 240/240 (100.0%) | 235/240 (97.9%) | 235/240 (97.9%) | n/a | n/a |
| B | unknown | 157/255 (61.6%) | 68/157 (43.3%) | 44/157 (28.0%) | 0/98 (0.0%) | 0/98 (0.0%) |
| B | wrong | 35/35 (100.0%) | 35/35 (100.0%) | 0/35 (0.0%) | n/a | n/a |
| C | all | 415/530 (78.3%) | 365/415 (88.0%) | 310/415 (74.7%) | 44/115 (38.3%) | 35/115 (30.4%) |
| C | correct | 214/240 (89.2%) | 210/214 (98.1%) | 209/214 (97.7%) | 25/26 (96.2%) | 25/26 (96.2%) |
| C | unknown | 169/255 (66.3%) | 123/169 (72.8%) | 98/169 (58.0%) | 16/86 (18.6%) | 10/86 (11.6%) |
| C | wrong | 32/35 (91.4%) | 32/32 (100.0%) | 3/32 (9.4%) | 3/3 (100.0%) | 0/3 (0.0%) |

| Application | Opportunities | A | B | C | C − A | A (verdict) | B (verdict) | C (verdict) | C − A (verdict) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| go-r-gitea | 250 | 113 | 79 | 107 | -6 | 94 | 63 | 86 | -8 |
| go-r-memos | 125 | 95 | 0 | 93 | -2 | 84 | 0 | 76 | -8 |
| go-r-open-code-review | 55 | 37 | 31 | 35 | -2 | 35 | 22 | 32 | -3 |
| go-r-prometheus | 185 | 128 | 113 | 115 | -13 | 122 | 101 | 108 | -14 |
| go-r-rclone | 180 | 111 | 0 | 86 | -25 | 54 | 0 | 21 | -33 |
| java-r-conductor | 195 | 128 | 0 | 49 | -79 | 110 | 0 | 41 | -69 |
| java-r-halo | 155 | 64 | 11 | 18 | -46 | 50 | 11 | 14 | -36 |
| python-r-moneyprinterturbo | 100 | 71 | 61 | 77 | 6 | 59 | 55 | 64 | 5 |
| python-r-strix | 90 | 61 | 43 | 59 | -2 | 50 | 27 | 43 | -7 |

| Inventory evidence | Opportunities | A | B | C | C − A | A (verdict) | B (verdict) | C (verdict) | C − A (verdict) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| assigned_elsewhere | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| correct | 240 | 226 | 235 | 235 | 9 | 215 | 235 | 234 | 19 |
| no_component | 500 | 334 | 0 | 228 | -106 | 248 | 0 | 138 | -110 |
| no_file | 70 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| no_overlap | 165 | 26 | 0 | 0 | -26 | 20 | 0 | 0 | -20 |
| other_family | 65 | 16 | 0 | 2 | -14 | 15 | 0 | 2 | -13 |
| unknown | 255 | 178 | 68 | 139 | -39 | 141 | 44 | 108 | -33 |
| wrong | 35 | 28 | 35 | 35 | 7 | 19 | 0 | 3 | -16 |

| Exact inventory match | Opportunities | A | B | C | C − A | A (verdict) | B (verdict) | C (verdict) | C − A (verdict) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| No | 805 | 376 | 0 | 230 | -146 | 283 | 0 | 140 | -143 |
| Yes | 530 | 432 | 338 | 409 | -23 | 375 | 279 | 345 | -30 |

## Matched follow-up · three repetitions

| Arm | Runs | Exact | Exact + verdict | Supported claims | USD | Seconds | Calls |
|---|---:|---:|---:|---:|---:|---:|---:|
| A | 27 | 482/801 (60.2%) | 385/801 (48.1%) | 1558/1740 (89.5%) | 0.422 [0.200, 1.666] | 113.5 [45.0, 701.6] | 18 [9, 56] |
| C | 27 | 402/801 (50.2%) | 303/801 (37.8%) | 1214/1527 (79.5%) | 0.371 [0.155, 1.153] | 88.5 [34.9, 350.5] | 13 [7, 34] |
| C+ | 27 | 437/801 (54.6%) | 347/801 (43.3%) | 1329/1522 (87.3%) | 0.412 [0.167, 0.955] | 115.9 [36.0, 293.7] | 17 [7, 42] |

Differences in percentage points and differences of medians.

| Arms | Exact | Exact + verdict | Precision | USD | Seconds | Calls |
|---|---:|---:|---:|---:|---:|---:|
| C − A | -10.0 | -10.2 | -10.0 | -0.051 | -25.0 | -5 |
| C+ − C | +4.4 | +5.5 | +7.8 | +0.041 | +27.5 | +4 |
| C+ − A | -5.6 | -4.7 | -2.2 | -0.010 | +2.5 | -1 |

Descriptive checks in percentage points. The mean gives each application equal weight. Each repetition pools its sites across applications in the same comparison. These repeated measurements share sites and are not independent samples.

| Arms | Measure | Apps higher | Tied | Lower | Mean across apps | By repetition |
|---|---:|---:|---:|---:|---:|---:|
| C − A | Exact | 1 | 2 | 6 | -10.4 | -9.0, -12.4, -8.6 |
| C − A | Exact + verdict | 1 | 0 | 8 | -11.9 | -4.9, -13.5, -12.4 |
| C+ − C | Exact | 4 | 2 | 3 | +7.1 | -4.5, +13.5, +4.1 |
| C+ − C | Exact + verdict | 6 | 0 | 3 | +9.2 | -5.6, +12.4, +9.7 |
| C+ − A | Exact | 2 | 2 | 5 | -3.3 | -13.5, +1.1, -4.5 |
| C+ − A | Exact + verdict | 3 | 1 | 5 | -2.7 | -10.5, -1.1, -2.6 |

A named match requires the same component, file and algorithm family. The last column counts named matches whose cited lines missed the call.

| Arm | Named | Named + verdict | Named only, lines missed |
|---|---:|---:|---:|
| A | 490/801 (61.2%) | 392/801 (48.9%) | 8 |
| C | 410/801 (51.2%) | 307/801 (38.3%) | 8 |
| C+ | 443/801 (55.3%) | 352/801 (43.9%) | 6 |

The last result event records how each session ended. The client reports a separate cost from the estimate based on the versioned price table. The budget comes from each recorded command.

| Arm | Successful end_turn | USD 10 budget | Highest client-reported USD |
|---|---:|---:|---:|
| A | 27/27 | 27/27 | 1.666 |
| C | 27/27 | 27/27 | 1.153 |
| C+ | 27/27 | 27/27 | 0.955 |

| Arm | No claims block | Undefined precision | Unlocated | Ignored | Inventory first | Inventory replies / calls | Replies saved to disk |
|---|---:|---:|---:|---:|---:|---:|---:|
| A | 0 | 0 | 0 | 429 | 0 | 0/0 | 0 |
| C | 0 | 0 | 136 | 1145 | 27 | 152/152 | 19 |
| C+ | 0 | 0 | 11 | 464 | 21 | 105/105 | 0 |

Exploratory breakdown. Non-inventory calls include shell commands that process inventory files. The last column conditions on finding the cited file. Unlocated claims remain unsupported in the score.

| Arm | Non-inventory calls | Unlocated claims | Located, unsupported | Supported / located |
|---|---:|---:|---:|---:|
| A | 18 [9, 56] | 0 | 182 | 1558/1740 (89.5%) |
| C | 7 [0, 32] | 136 | 177 | 1214/1391 (87.3%) |
| C+ | 13 [6, 36] | 11 | 182 | 1329/1511 (88.0%) |

Tool counts include attempts. The next table checks non-inventory replies for an error flag. Unknown tools are a subset of errors. Network and path flags are pattern matches in arguments. They do not establish that a command accessed an external resource.

| Arm | Non-error / other attempts | Errors | Unknown tool | Median non-error | Network flags | Path flags |
|---|---:|---:|---:|---:|---:|---:|
| A | 510/512 | 2 | 0 | 18 | 4 | 105 |
| C | 212/218 | 6 | 2 | 6 | 2 | 53 |
| C+ | 384/391 | 7 | 5 | 13 | 4 | 69 |

Unlocated claim subsets overlap. An inventory overlap alone earns no credit.

| Arm | Unlocated | Unresolved component | Invalid span | Inventory overlap |
|---|---:|---:|---:|---:|
| A | 0 | 0 | 0 | 0 |
| C | 136 | 77 | 2 | 135 |
| C+ | 11 | 11 | 0 | 11 |

| Application | A unlocated | C unlocated | C+ unlocated | A replies on disk | C replies on disk | C+ replies on disk |
|---|---:|---:|---:|---:|---:|---:|
| go-r-gitea | 0 | 61 | 6 | 0 | 6 | 0 |
| go-r-memos | 0 | 3 | 0 | 0 | 0 | 0 |
| go-r-open-code-review | 0 | 0 | 0 | 0 | 0 | 0 |
| go-r-prometheus | 0 | 13 | 5 | 0 | 0 | 0 |
| go-r-rclone | 0 | 0 | 0 | 0 | 0 | 0 |
| java-r-conductor | 0 | 0 | 0 | 0 | 0 | 0 |
| java-r-halo | 0 | 1 | 0 | 0 | 12 | 0 |
| python-r-moneyprinterturbo | 0 | 58 | 0 | 0 | 1 | 0 |
| python-r-strix | 0 | 0 | 0 | 0 | 0 | 0 |

Out-of-scope claims remain outside the precision denominator. Each fraction counts ignored claims over every claim in the answer blocks.

| Application | A ignored / all | C ignored / all | C+ ignored / all |
|---|---:|---:|---:|
| go-r-gitea | 75/466 (16.1%) | 227/628 (36.1%) | 83/447 (18.6%) |
| go-r-memos | 55/168 (32.7%) | 55/142 (38.7%) | 85/173 (49.1%) |
| go-r-open-code-review | 14/51 (27.5%) | 34/60 (56.7%) | 35/59 (59.3%) |
| go-r-prometheus | 159/335 (47.5%) | 257/433 (59.4%) | 120/288 (41.7%) |
| go-r-rclone | 108/580 (18.6%) | 124/546 (22.7%) | 131/525 (25.0%) |
| java-r-conductor | 0/143 (0.0%) | 0/117 (0.0%) | 0/57 (0.0%) |
| java-r-halo | 12/118 (10.2%) | 322/342 (94.2%) | 0/99 (0.0%) |
| python-r-moneyprinterturbo | 2/170 (1.2%) | 72/261 (27.6%) | 2/154 (1.3%) |
| python-r-strix | 4/138 (2.9%) | 54/143 (37.8%) | 8/184 (4.3%) |

Matching inventory records in structured search pages or individual replies. The other column includes records saved to disk, which a later command could still read. Rows group opportunities by the inventory verdict. Query choice and answer quality can be related.

| Arm | Inventory | Inline / available | Exact inline | With verdict | Exact other | With verdict |
|---|---:|---:|---:|---:|---:|---:|
| C | all | 250/318 (78.6%) | 199/250 (79.6%) | 165/250 (66.0%) | 19/68 (27.9%) | 17/68 (25.0%) |
| C | correct | 128/144 (88.9%) | 125/128 (97.7%) | 125/128 (97.7%) | 14/16 (87.5%) | 14/16 (87.5%) |
| C | unknown | 103/153 (67.3%) | 55/103 (53.4%) | 40/103 (38.8%) | 3/50 (6.0%) | 3/50 (6.0%) |
| C | wrong | 19/21 (90.5%) | 19/19 (100.0%) | 0/19 (0.0%) | 2/2 (100.0%) | 0/2 (0.0%) |
| C+ | all | 201/318 (63.2%) | 184/201 (91.5%) | 163/201 (81.1%) | 81/117 (69.2%) | 69/117 (59.0%) |
| C+ | correct | 118/144 (81.9%) | 108/118 (91.5%) | 108/118 (91.5%) | 25/26 (96.2%) | 23/26 (88.5%) |
| C+ | unknown | 68/153 (44.4%) | 63/68 (92.6%) | 49/68 (72.1%) | 52/85 (61.2%) | 44/85 (51.8%) |
| C+ | wrong | 15/21 (71.4%) | 13/15 (86.7%) | 6/15 (40.0%) | 4/6 (66.7%) | 2/6 (33.3%) |

| Application | Opportunities | A | C | C+ | C − A | C+ − C | C+ − A | A (verdict) | C (verdict) | C+ (verdict) | C − A (verdict) | C+ − C (verdict) | C+ − A (verdict) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| go-r-gitea | 150 | 67 | 57 | 61 | -10 | 4 | -6 | 57 | 44 | 52 | -13 | 8 | -5 |
| go-r-memos | 75 | 57 | 57 | 57 | 0 | 0 | 0 | 53 | 38 | 55 | -15 | 17 | 2 |
| go-r-open-code-review | 33 | 24 | 21 | 21 | -3 | 0 | -3 | 24 | 18 | 20 | -6 | 2 | -4 |
| go-r-prometheus | 111 | 72 | 72 | 63 | 0 | -9 | -9 | 69 | 67 | 58 | -2 | -9 | -11 |
| go-r-rclone | 108 | 65 | 67 | 64 | 2 | -3 | -1 | 23 | 35 | 18 | 12 | -17 | -5 |
| java-r-conductor | 117 | 70 | 60 | 27 | -10 | -33 | -43 | 57 | 48 | 21 | -9 | -27 | -36 |
| java-r-halo | 93 | 51 | 3 | 54 | -48 | 51 | 3 | 40 | 3 | 47 | -37 | 44 | 7 |
| python-r-moneyprinterturbo | 60 | 47 | 43 | 47 | -4 | 4 | 0 | 38 | 37 | 38 | -1 | 1 | 0 |
| python-r-strix | 54 | 29 | 22 | 43 | -7 | 21 | 14 | 24 | 13 | 38 | -11 | 25 | 14 |

| Inventory evidence | Opportunities | A | C | C+ | C − A | C+ − C | C+ − A | A (verdict) | C (verdict) | C+ (verdict) | C − A (verdict) | C+ − C (verdict) | C+ − A (verdict) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| assigned_elsewhere | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| correct | 144 | 135 | 139 | 133 | 4 | -6 | -2 | 133 | 139 | 131 | 6 | -8 | -2 |
| no_component | 300 | 192 | 184 | 148 | -8 | -36 | -44 | 133 | 121 | 94 | -12 | -27 | -39 |
| no_file | 42 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| no_overlap | 99 | 21 | 0 | 18 | -21 | 18 | -3 | 16 | 0 | 15 | -16 | 15 | -1 |
| other_family | 39 | 5 | 0 | 6 | -5 | 6 | 1 | 5 | 0 | 6 | -5 | 6 | 1 |
| unknown | 153 | 111 | 58 | 115 | -53 | 57 | 4 | 86 | 43 | 93 | -43 | 50 | 7 |
| wrong | 21 | 18 | 21 | 17 | 3 | -4 | -1 | 12 | 0 | 8 | -12 | 8 | -4 |

| Exact inventory match | Opportunities | A | C | C+ | C − A | C+ − C | C+ − A | A (verdict) | C (verdict) | C+ (verdict) | C − A (verdict) | C+ − C (verdict) | C+ − A (verdict) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| No | 483 | 218 | 184 | 172 | -34 | -12 | -46 | 154 | 121 | 115 | -33 | -6 | -39 |
| Yes | 318 | 264 | 218 | 265 | -46 | 47 | 1 | 231 | 182 | 232 | -49 | 50 | 1 |

### Offline replay of additions to A

Every original claim stays in the answer. No extra model session. The final column measures support among the additions that count in scoring.

| Application | Added | Ignored additions | A exact | After | A + verdict | After | A supported | After | Added supported |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| go-r-gitea | 248 | 169 | 67/150 (44.7%) | 69/150 (46.0%) | 57/150 (38.0%) | 59/150 (39.3%) | 353/391 (90.3%) | 366/470 (77.9%) | 13/79 (16.5%) |
| go-r-memos | 0 | 0 | 57/75 (76.0%) | 57/75 (76.0%) | 53/75 (70.7%) | 53/75 (70.7%) | 108/113 (95.6%) | 108/113 (95.6%) | n/a |
| go-r-open-code-review | 21 | 21 | 24/33 (72.7%) | 24/33 (72.7%) | 24/33 (72.7%) | 24/33 (72.7%) | 37/37 (100.0%) | 37/37 (100.0%) | n/a |
| go-r-prometheus | 104 | 99 | 72/111 (64.9%) | 73/111 (65.8%) | 69/111 (62.2%) | 70/111 (63.1%) | 165/176 (93.8%) | 168/181 (92.8%) | 3/5 (60.0%) |
| go-r-rclone | 0 | 0 | 65/108 (60.2%) | 65/108 (60.2%) | 23/108 (21.3%) | 23/108 (21.3%) | 391/472 (82.8%) | 391/472 (82.8%) | n/a |
| java-r-conductor | 0 | 0 | 70/117 (59.8%) | 70/117 (59.8%) | 57/117 (48.7%) | 57/117 (48.7%) | 133/143 (93.0%) | 133/143 (93.0%) | n/a |
| java-r-halo | 492 | 490 | 51/93 (54.8%) | 53/93 (57.0%) | 40/93 (43.0%) | 42/93 (45.2%) | 94/106 (88.7%) | 96/108 (88.9%) | 2/2 (100.0%) |
| python-r-moneyprinterturbo | 45 | 34 | 47/60 (78.3%) | 47/60 (78.3%) | 38/60 (63.3%) | 38/60 (63.3%) | 149/168 (88.7%) | 157/179 (87.7%) | 8/11 (72.7%) |
| python-r-strix | 61 | 34 | 29/54 (53.7%) | 36/54 (66.7%) | 24/54 (44.4%) | 28/54 (51.9%) | 128/134 (95.5%) | 152/161 (94.4%) | 24/27 (88.9%) |
| Total | 971 | 847 | 482/801 (60.2%) | 494/801 (61.7%) | 385/801 (48.1%) | 394/801 (49.2%) | 1558/1740 (89.5%) | 1608/1864 (86.3%) | 50/124 (40.3%) |

| Change from A (pp) | Exact | Exact + verdict | Supported claims |
|---|---:|---:|---:|
| After − A | +1.5 | +1.1 | -3.3 |

## Supplemental Go recovery check · three repetitions

| Arm | Runs | Exact | Exact + verdict | Supported claims | USD | Seconds | Calls |
|---|---:|---:|---:|---:|---:|---:|---:|
| A | 6 | 125/183 (68.3%) | 97/183 (53.0%) | 492/553 (89.0%) | 0.524 [0.287, 1.068] | 164.7 [95.8, 320.5] | 19 [12, 30] |
| C | 6 | 114/183 (62.3%) | 107/183 (58.5%) | 308/463 (66.5%) | 0.559 [0.399, 0.805] | 123.6 [66.9, 228.3] | 16.5 [9, 22] |
| C+ | 6 | 123/183 (67.2%) | 107/183 (58.5%) | 467/685 (68.2%) | 0.782 [0.357, 1.211] | 185.0 [111.8, 309.4] | 24 [19, 32] |

Differences in percentage points and differences of medians.

| Arms | Exact | Exact + verdict | Precision | USD | Seconds | Calls |
|---|---:|---:|---:|---:|---:|---:|
| C − A | -6.0 | +5.5 | -22.4 | +0.035 | -41.1 | -2.5 |
| C+ − C | +4.9 | +0.0 | +1.7 | +0.223 | +61.4 | +7.5 |
| C+ − A | -1.1 | +5.5 | -20.8 | +0.258 | +20.3 | +5 |

Descriptive checks in percentage points. The mean gives each application equal weight. Each repetition pools its sites across applications in the same comparison. These repeated measurements share sites and are not independent samples.

| Arms | Measure | Apps higher | Tied | Lower | Mean across apps | By repetition |
|---|---:|---:|---:|---:|---:|---:|
| C − A | Exact | 0 | 0 | 2 | -5.5 | -1.6, -6.6, -9.8 |
| C − A | Exact + verdict | 2 | 0 | 0 | +5.4 | +4.9, +6.6, +4.9 |
| C+ − C | Exact | 2 | 0 | 0 | +4.4 | +0.0, +6.6, +8.2 |
| C+ − C | Exact + verdict | 1 | 0 | 1 | -0.4 | -4.9, +1.6, +3.3 |
| C+ − A | Exact | 0 | 0 | 2 | -1.1 | -1.6, +0.0, -1.6 |
| C+ − A | Exact + verdict | 2 | 0 | 0 | +5.0 | +0.0, +8.2, +8.2 |

A named match requires the same component, file and algorithm family. The last column counts named matches whose cited lines missed the call.

| Arm | Named | Named + verdict | Named only, lines missed |
|---|---:|---:|---:|
| A | 126/183 (68.9%) | 97/183 (53.0%) | 1 |
| C | 114/183 (62.3%) | 107/183 (58.5%) | 0 |
| C+ | 124/183 (67.8%) | 107/183 (58.5%) | 1 |

The last result event records how each session ended. The client reports a separate cost from the estimate based on the versioned price table. The budget comes from each recorded command.

| Arm | Successful end_turn | USD 10 budget | Highest client-reported USD |
|---|---:|---:|---:|
| A | 6/6 | 6/6 | 1.068 |
| C | 6/6 | 6/6 | 0.805 |
| C+ | 6/6 | 6/6 | 1.211 |

| Arm | No claims block | Undefined precision | Unlocated | Ignored | Inventory first | Inventory replies / calls | Replies saved to disk |
|---|---:|---:|---:|---:|---:|---:|---:|
| A | 0 | 0 | 0 | 191 | 0 | 0/0 | 0 |
| C | 0 | 0 | 91 | 301 | 6 | 46/46 | 4 |
| C+ | 0 | 0 | 72 | 343 | 6 | 45/45 | 0 |

Exploratory breakdown. Non-inventory calls include shell commands that process inventory files. The last column conditions on finding the cited file. Unlocated claims remain unsupported in the score.

| Arm | Non-inventory calls | Unlocated claims | Located, unsupported | Supported / located |
|---|---:|---:|---:|---:|
| A | 19 [12, 30] | 0 | 61 | 492/553 (89.0%) |
| C | 9.5 [0, 13] | 91 | 64 | 308/372 (82.8%) |
| C+ | 17.5 [11, 23] | 72 | 146 | 467/613 (76.2%) |

Tool counts include attempts. The next table checks non-inventory replies for an error flag. Unknown tools are a subset of errors. Network and path flags are pattern matches in arguments. They do not establish that a command accessed an external resource.

| Arm | Non-error / other attempts | Errors | Unknown tool | Median non-error | Network flags | Path flags |
|---|---:|---:|---:|---:|---:|---:|
| A | 113/116 | 3 | 2 | 19 | 0 | 38 |
| C | 44/45 | 1 | 0 | 9.5 | 0 | 9 |
| C+ | 95/100 | 5 | 3 | 16.5 | 4 | 15 |

Unlocated claim subsets overlap. An inventory overlap alone earns no credit.

| Arm | Unlocated | Unresolved component | Invalid span | Inventory overlap |
|---|---:|---:|---:|---:|
| A | 0 | 0 | 0 | 0 |
| C | 91 | 91 | 0 | 91 |
| C+ | 72 | 72 | 0 | 72 |

| Application | A unlocated | C unlocated | C+ unlocated | A replies on disk | C replies on disk | C+ replies on disk |
|---|---:|---:|---:|---:|---:|---:|
| go-r-memos | 0 | 60 | 25 | 0 | 0 | 0 |
| go-r-rclone | 0 | 31 | 47 | 0 | 4 | 0 |

Out-of-scope claims remain outside the precision denominator. Each fraction counts ignored claims over every claim in the answer blocks.

| Application | A ignored / all | C ignored / all | C+ ignored / all |
|---|---:|---:|---:|
| go-r-memos | 66/159 (41.5%) | 179/329 (54.4%) | 81/190 (42.6%) |
| go-r-rclone | 125/585 (21.4%) | 122/435 (28.0%) | 262/838 (31.3%) |

Matching inventory records in structured search pages or individual replies. The other column includes records saved to disk, which a later command could still read. Rows group opportunities by the inventory verdict. Query choice and answer quality can be related.

| Arm | Inventory | Inline / available | Exact inline | With verdict | Exact other | With verdict |
|---|---:|---:|---:|---:|---:|---:|
| C | all | 100/120 (83.3%) | 96/100 (96.0%) | 89/100 (89.0%) | 16/20 (80.0%) | 16/20 (80.0%) |
| C | correct | 79/93 (84.9%) | 79/79 (100.0%) | 79/79 (100.0%) | 14/14 (100.0%) | 14/14 (100.0%) |
| C | unknown | 18/24 (75.0%) | 14/18 (77.8%) | 10/18 (55.6%) | 2/6 (33.3%) | 2/6 (33.3%) |
| C | wrong | 3/3 (100.0%) | 3/3 (100.0%) | 0/3 (0.0%) | n/a | n/a |
| C+ | all | 100/120 (83.3%) | 100/100 (100.0%) | 87/100 (87.0%) | 20/20 (100.0%) | 17/20 (85.0%) |
| C+ | correct | 79/93 (84.9%) | 79/79 (100.0%) | 77/79 (97.5%) | 14/14 (100.0%) | 12/14 (85.7%) |
| C+ | unknown | 18/24 (75.0%) | 18/18 (100.0%) | 10/18 (55.6%) | 6/6 (100.0%) | 5/6 (83.3%) |
| C+ | wrong | 3/3 (100.0%) | 3/3 (100.0%) | 0/3 (0.0%) | n/a | n/a |

| Application | Opportunities | A | C | C+ | C − A | C+ − C | C+ − A | A (verdict) | C (verdict) | C+ (verdict) | C − A (verdict) | C+ − C (verdict) | C+ − A (verdict) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| go-r-memos | 75 | 58 | 56 | 57 | -2 | 1 | -1 | 49 | 53 | 51 | 4 | -2 | 2 |
| go-r-rclone | 108 | 67 | 58 | 66 | -9 | 8 | -1 | 48 | 54 | 56 | 6 | 2 | 8 |

| Inventory evidence | Opportunities | A | C | C+ | C − A | C+ − C | C+ − A | A (verdict) | C (verdict) | C+ (verdict) | C − A (verdict) | C+ − C (verdict) | C+ − A (verdict) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| correct | 93 | 93 | 93 | 93 | 0 | 0 | 0 | 75 | 93 | 89 | 18 | -4 | 14 |
| no_file | 9 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| no_overlap | 42 | 2 | 0 | 0 | -2 | 0 | -2 | 2 | 0 | 0 | -2 | 0 | -2 |
| other_family | 12 | 3 | 2 | 3 | -1 | 1 | 0 | 3 | 2 | 3 | -1 | 1 | 0 |
| unknown | 24 | 24 | 16 | 24 | -8 | 8 | 0 | 17 | 12 | 15 | -5 | 3 | -2 |
| wrong | 3 | 3 | 3 | 3 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |

| Exact inventory match | Opportunities | A | C | C+ | C − A | C+ − C | C+ − A | A (verdict) | C (verdict) | C+ (verdict) | C − A (verdict) | C+ − C (verdict) | C+ − A (verdict) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| No | 63 | 5 | 2 | 3 | -3 | 1 | -2 | 5 | 2 | 3 | -3 | 1 | -2 |
| Yes | 120 | 120 | 112 | 120 | -8 | 8 | 0 | 92 | 105 | 104 | 13 | -1 | 12 |

### Offline replay of additions to A

Every original claim stays in the answer. No extra model session. The final column measures support among the additions that count in scoring.

| Application | Added | Ignored additions | A exact | After | A + verdict | After | A supported | After | Added supported |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| go-r-memos | 10 | 10 | 58/75 (77.3%) | 58/75 (77.3%) | 49/75 (65.3%) | 49/75 (65.3%) | 90/93 (96.8%) | 90/93 (96.8%) | n/a |
| go-r-rclone | 84 | 46 | 67/108 (62.0%) | 67/108 (62.0%) | 48/108 (44.4%) | 48/108 (44.4%) | 402/460 (87.4%) | 419/498 (84.1%) | 17/38 (44.7%) |
| Total | 94 | 56 | 125/183 (68.3%) | 125/183 (68.3%) | 97/183 (53.0%) | 97/183 (53.0%) | 492/553 (89.0%) | 509/591 (86.1%) | 17/38 (44.7%) |

| Change from A (pp) | Exact | Exact + verdict | Supported claims |
|---|---:|---:|---:|
| After − A | +0.0 | +0.0 | -2.8 |

## Supplemental Conductor recovery check · three repetitions

| Arm | Runs | Exact | Exact + verdict | Supported claims | USD | Seconds | Calls |
|---|---:|---:|---:|---:|---:|---:|---:|
| A | 3 | 72/117 (61.5%) | 57/117 (48.7%) | 132/140 (94.3%) | 0.371 [0.173, 0.392] | 110.4 [55.4, 140.1] | 14 [7, 15] |
| C | 3 | 31/117 (26.5%) | 29/117 (24.8%) | 72/190 (37.9%) | 0.516 [0.275, 0.604] | 108.0 [47.9, 142.7] | 14 [12, 20] |
| C+ | 3 | 53/117 (45.3%) | 50/117 (42.7%) | 106/108 (98.1%) | 0.455 [0.369, 0.624] | 93.5 [70.8, 172.8] | 17 [15, 20] |

Differences in percentage points and differences of medians.

| Arms | Exact | Exact + verdict | Precision | USD | Seconds | Calls |
|---|---:|---:|---:|---:|---:|---:|
| C − A | -35.0 | -23.9 | -56.4 | +0.144 | -2.4 | +0 |
| C+ − C | +18.8 | +17.9 | +60.3 | -0.060 | -14.5 | +3 |
| C+ − A | -16.2 | -6.0 | +3.9 | +0.084 | -17.0 | +3 |

Descriptive checks in percentage points. The mean gives each application equal weight. Each repetition pools its sites across applications in the same comparison. These repeated measurements share sites and are not independent samples.

| Arms | Measure | Apps higher | Tied | Lower | Mean across apps | By repetition |
|---|---:|---:|---:|---:|---:|---:|
| C − A | Exact | 0 | 0 | 1 | -35.0 | +5.1, -38.5, -71.8 |
| C − A | Exact + verdict | 0 | 0 | 1 | -23.9 | +10.3, -28.2, -53.8 |
| C+ − C | Exact | 1 | 0 | 0 | +18.8 | +35.9, -2.6, +23.1 |
| C+ − C | Exact + verdict | 1 | 0 | 0 | +17.9 | +33.3, -2.6, +23.1 |
| C+ − A | Exact | 0 | 0 | 1 | -16.2 | +41.0, -41.0, -48.7 |
| C+ − A | Exact + verdict | 0 | 0 | 1 | -6.0 | +43.6, -30.8, -30.8 |

A named match requires the same component, file and algorithm family. The last column counts named matches whose cited lines missed the call.

| Arm | Named | Named + verdict | Named only, lines missed |
|---|---:|---:|---:|
| A | 72/117 (61.5%) | 57/117 (48.7%) | 0 |
| C | 33/117 (28.2%) | 31/117 (26.5%) | 2 |
| C+ | 53/117 (45.3%) | 50/117 (42.7%) | 0 |

The last result event records how each session ended. The client reports a separate cost from the estimate based on the versioned price table. The budget comes from each recorded command.

| Arm | Successful end_turn | USD 10 budget | Highest client-reported USD |
|---|---:|---:|---:|
| A | 3/3 | 3/3 | 0.392 |
| C | 3/3 | 3/3 | 0.604 |
| C+ | 3/3 | 3/3 | 0.624 |

| Arm | No claims block | Undefined precision | Unlocated | Ignored | Inventory first | Inventory replies / calls | Replies saved to disk |
|---|---:|---:|---:|---:|---:|---:|---:|
| A | 0 | 0 | 3 | 3 | 0 | 0/0 | 0 |
| C | 0 | 0 | 17 | 73 | 3 | 27/27 | 15 |
| C+ | 0 | 0 | 0 | 0 | 3 | 17/17 | 0 |

Exploratory breakdown. Non-inventory calls include shell commands that process inventory files. The last column conditions on finding the cited file. Unlocated claims remain unsupported in the score.

| Arm | Non-inventory calls | Unlocated claims | Located, unsupported | Supported / located |
|---|---:|---:|---:|---:|
| A | 14 [7, 15] | 3 | 5 | 132/137 (96.4%) |
| C | 5 [4, 10] | 17 | 101 | 72/173 (41.6%) |
| C+ | 11 [8, 16] | 0 | 2 | 106/108 (98.1%) |

Tool counts include attempts. The next table checks non-inventory replies for an error flag. Unknown tools are a subset of errors. Network and path flags are pattern matches in arguments. They do not establish that a command accessed an external resource.

| Arm | Non-error / other attempts | Errors | Unknown tool | Median non-error | Network flags | Path flags |
|---|---:|---:|---:|---:|---:|---:|
| A | 36/36 | 0 | 0 | 14 | 0 | 18 |
| C | 18/19 | 1 | 0 | 4 | 0 | 14 |
| C+ | 35/35 | 0 | 0 | 11 | 0 | 13 |

Unlocated claim subsets overlap. An inventory overlap alone earns no credit.

| Arm | Unlocated | Unresolved component | Invalid span | Inventory overlap |
|---|---:|---:|---:|---:|
| A | 3 | 0 | 0 | 0 |
| C | 17 | 17 | 0 | 17 |
| C+ | 0 | 0 | 0 | 0 |

| Application | A unlocated | C unlocated | C+ unlocated | A replies on disk | C replies on disk | C+ replies on disk |
|---|---:|---:|---:|---:|---:|---:|
| java-r-conductor | 3 | 17 | 0 | 0 | 15 | 0 |

Out-of-scope claims remain outside the precision denominator. Each fraction counts ignored claims over every claim in the answer blocks.

| Application | A ignored / all | C ignored / all | C+ ignored / all |
|---|---:|---:|---:|
| java-r-conductor | 3/143 (2.1%) | 73/263 (27.8%) | 0/108 (0.0%) |

Matching inventory records in structured search pages or individual replies. The other column includes records saved to disk, which a later command could still read. Rows group opportunities by the inventory verdict. Query choice and answer quality can be related.

| Arm | Inventory | Inline / available | Exact inline | With verdict | Exact other | With verdict |
|---|---:|---:|---:|---:|---:|---:|
| C | all | 39/69 (56.5%) | 25/39 (64.1%) | 23/39 (59.0%) | 6/30 (20.0%) | 6/30 (20.0%) |
| C | correct | 30/36 (83.3%) | 23/30 (76.7%) | 23/30 (76.7%) | 6/6 (100.0%) | 6/6 (100.0%) |
| C | unknown | 6/30 (20.0%) | 0/6 (0.0%) | 0/6 (0.0%) | 0/24 (0.0%) | 0/24 (0.0%) |
| C | wrong | 3/3 (100.0%) | 2/3 (66.7%) | 0/3 (0.0%) | n/a | n/a |
| C+ | all | 37/69 (53.6%) | 16/37 (43.2%) | 15/37 (40.5%) | 21/32 (65.6%) | 19/32 (59.4%) |
| C+ | correct | 18/36 (50.0%) | 14/18 (77.8%) | 14/18 (77.8%) | 12/18 (66.7%) | 12/18 (66.7%) |
| C+ | unknown | 17/30 (56.7%) | 1/17 (5.9%) | 1/17 (5.9%) | 8/13 (61.5%) | 6/13 (46.2%) |
| C+ | wrong | 2/3 (66.7%) | 1/2 (50.0%) | 0/2 (0.0%) | 1/1 (100.0%) | 1/1 (100.0%) |

| Application | Opportunities | A | C | C+ | C − A | C+ − C | C+ − A | A (verdict) | C (verdict) | C+ (verdict) | C − A (verdict) | C+ − C (verdict) | C+ − A (verdict) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| java-r-conductor | 117 | 72 | 31 | 53 | -41 | 22 | -19 | 57 | 29 | 50 | -28 | 21 | -7 |

| Inventory evidence | Opportunities | A | C | C+ | C − A | C+ − C | C+ − A | A (verdict) | C (verdict) | C+ (verdict) | C − A (verdict) | C+ − C (verdict) | C+ − A (verdict) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| correct | 36 | 25 | 29 | 26 | 4 | -3 | 1 | 21 | 29 | 26 | 8 | -3 | 5 |
| no_overlap | 30 | 20 | 0 | 11 | -20 | 11 | -9 | 17 | 0 | 11 | -17 | 11 | -6 |
| other_family | 18 | 7 | 0 | 5 | -7 | 5 | -2 | 7 | 0 | 5 | -7 | 5 | -2 |
| unknown | 30 | 18 | 0 | 9 | -18 | 9 | -9 | 11 | 0 | 7 | -11 | 7 | -4 |
| wrong | 3 | 2 | 2 | 2 | 0 | 0 | 0 | 1 | 0 | 1 | -1 | 1 | 0 |

| Exact inventory match | Opportunities | A | C | C+ | C − A | C+ − C | C+ − A | A (verdict) | C (verdict) | C+ (verdict) | C − A (verdict) | C+ − C (verdict) | C+ − A (verdict) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| No | 48 | 27 | 0 | 16 | -27 | 16 | -11 | 24 | 0 | 16 | -24 | 16 | -8 |
| Yes | 69 | 45 | 31 | 37 | -14 | 6 | -8 | 33 | 29 | 34 | -4 | 5 | 1 |

### Offline replay of additions to A

Every original claim stays in the answer. No extra model session. The final column measures support among the additions that count in scoring.

| Application | Added | Ignored additions | A exact | After | A + verdict | After | A supported | After | Added supported |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| java-r-conductor | 443 | 393 | 72/117 (61.5%) | 82/117 (70.1%) | 57/117 (48.7%) | 66/117 (56.4%) | 132/140 (94.3%) | 161/190 (84.7%) | 29/50 (58.0%) |
| Total | 443 | 393 | 72/117 (61.5%) | 82/117 (70.1%) | 57/117 (48.7%) | 66/117 (56.4%) | 132/140 (94.3%) | 161/190 (84.7%) | 29/50 (58.0%) |

| Change from A (pp) | Exact | Exact + verdict | Supported claims |
|---|---:|---:|---:|
| After − A | +8.5 | +7.7 | -9.5 |
