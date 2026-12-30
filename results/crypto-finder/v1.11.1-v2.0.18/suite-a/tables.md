### Language × tool

| Language | Tool | P op | R op | F1 op | P obj | R obj | F1 obj | TP / FP / FN op | Attributed op | Attributed obj |
|---|---|---:|---:|---:|---:|---:|---:|---|---|---|
| python | crypto-finder | 0.980 | 0.997 | 0.988 | 0.972 | 0.995 | 0.984 | 294 / 6 / 1 | 264 / 294 (0.898) | 198 / 211 (0.938) |
| python | sonar-cryptography | 0.921 | 0.119 | 0.210 | 0.917 | 0.156 | 0.266 | 35 / 3 / 260 | 31 / 35 (0.886) | 30 / 33 (0.909) |
| python | cdxgen | n/a | 0.000 | 0.000 | n/a | 0.000 | 0.000 | 0 / 0 / 295 | 0 / 0 (n/a) | 0 / 0 (n/a) |
| javascript | crypto-finder | 0.997 | 1.000 | 0.999 | 0.996 | 1.000 | 0.998 | 373 / 1 / 0 | 319 / 373 (0.855) | 259 / 279 (0.928) |
| javascript | cdxgen | 1.000 | 0.086 | 0.158 | 1.000 | 0.090 | 0.164 | 32 / 0 / 341 | 7 / 32 (0.219) | 7 / 25 (0.280) |
| rust | crypto-finder | 0.980 | 0.990 | 0.985 | 0.974 | 0.987 | 0.980 | 195 / 4 / 2 | 165 / 195 (0.846) | 134 / 149 (0.899) |
| rust | cdxgen | 0.477 | 0.157 | 0.237 | 0.460 | 0.192 | 0.271 | 31 / 34 / 166 | 18 / 31 (0.581) | 16 / 29 (0.552) |
| go | crypto-finder | 0.995 | 0.995 | 0.995 | 0.993 | 0.993 | 0.993 | 201 / 1 / 1 | 170 / 201 (0.846) | 138 / 151 (0.914) |
| go | sonar-cryptography | 1.000 | 0.243 | 0.390 | 1.000 | 0.276 | 0.433 | 49 / 0 / 153 | 40 / 49 (0.816) | 40 / 42 (0.952) |
| go | cdxgen | 0.533 | 0.243 | 0.333 | 0.506 | 0.289 | 0.368 | 49 / 43 / 153 | 35 / 49 (0.714) | 31 / 44 (0.705) |
| java | crypto-finder | 0.994 | 1.000 | 0.997 | 0.991 | 1.000 | 0.995 | 349 / 2 / 0 | 297 / 349 (0.851) | 210 / 221 (0.950) |
| java | sonar-cryptography | 0.623 | 0.189 | 0.290 | 0.500 | 0.181 | 0.266 | 66 / 40 / 283 | 57 / 66 (0.864) | 37 / 40 (0.925) |
| java | cdxgen | n/a | 0.000 | 0.000 | n/a | 0.000 | 0.000 | 0 / 0 / 349 | 0 / 0 (n/a) | 0 / 0 (n/a) |

### Asset type × tool, all languages

Each tool's rows sum the pilots it ran on.

| Asset type | Tool | P op | R op | F1 op | P obj | R obj | F1 obj | TP / FP / FN op | Attributed op |
|---|---|---:|---:|---:|---:|---:|---:|---|---|
| algorithm | crypto-finder | 0.993 | 0.999 | 0.996 | 0.989 | 0.998 | 0.994 | 954 / 7 / 1 | 757 / 954 (0.794) |
| algorithm | sonar-cryptography | 0.986 | 0.236 | 0.381 | 0.981 | 0.273 | 0.428 | 137 / 2 / 444 | 115 / 137 (0.839) |
| algorithm | cdxgen | 1.000 | 0.064 | 0.120 | 1.000 | 0.084 | 0.154 | 61 / 0 / 894 | 22 / 61 (0.361) |
| certificate | crypto-finder | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 49 / 0 / 0 | 49 / 49 (1.000) |
| certificate | sonar-cryptography | n/a | 0.000 | 0.000 | n/a | 0.000 | 0.000 | 0 / 0 / 21 | 0 / 0 (n/a) |
| certificate | cdxgen | 0.000 | 0.000 | 0.000 | 0.000 | 0.000 | 0.000 | 0 / 3 / 49 | 0 / 0 (n/a) |
| protocol | crypto-finder | 0.884 | 1.000 | 0.938 | 0.884 | 1.000 | 0.938 | 38 / 5 / 0 | 38 / 38 (1.000) |
| protocol | sonar-cryptography | 1.000 | 0.050 | 0.095 | 1.000 | 0.050 | 0.095 | 1 / 0 / 19 | 1 / 1 (1.000) |
| protocol | cdxgen | 0.500 | 0.026 | 0.050 | 0.500 | 0.026 | 0.050 | 1 / 1 / 37 | 1 / 1 (1.000) |
| related-crypto-material | crypto-finder | 0.995 | 0.992 | 0.993 | 0.994 | 0.991 | 0.992 | 371 / 2 / 3 | 371 / 371 (1.000) |
| related-crypto-material | sonar-cryptography | 0.226 | 0.054 | 0.087 | 0.226 | 0.066 | 0.102 | 12 / 41 / 212 | 12 / 12 (1.000) |
| related-crypto-material | cdxgen | 0.407 | 0.134 | 0.201 | 0.376 | 0.139 | 0.203 | 50 / 73 / 324 | 37 / 50 (0.740) |

### crypto-finder, language × asset type

| Language | Asset type | P op | R op | F1 op | P obj | R obj | F1 obj | TP / FP / FN op | Attributed op |
|---|---|---:|---:|---:|---:|---:|---:|---|---|
| python | algorithm | 0.980 | 0.995 | 0.988 | 0.972 | 0.993 | 0.982 | 201 / 4 / 1 | 171 / 201 (0.851) |
| python | certificate | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 7 / 0 / 0 | 7 / 7 (1.000) |
| python | protocol | 0.800 | 1.000 | 0.889 | 0.800 | 1.000 | 0.889 | 8 / 2 / 0 | 8 / 8 (1.000) |
| python | related-crypto-material | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 78 / 0 / 0 | 78 / 78 (1.000) |
| javascript | algorithm | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 262 / 0 / 0 | 208 / 262 (0.794) |
| javascript | certificate | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 14 / 0 / 0 | 14 / 14 (1.000) |
| javascript | protocol | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 3 / 0 / 0 | 3 / 3 (1.000) |
| javascript | related-crypto-material | 0.989 | 1.000 | 0.995 | 0.989 | 1.000 | 0.994 | 94 / 1 / 0 | 94 / 94 (1.000) |
| rust | algorithm | 0.982 | 1.000 | 0.991 | 0.975 | 1.000 | 0.988 | 112 / 2 / 0 | 82 / 112 (0.732) |
| rust | certificate | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 14 / 0 / 0 | 14 / 14 (1.000) |
| rust | protocol | 0.882 | 1.000 | 0.938 | 0.882 | 1.000 | 0.938 | 15 / 2 / 0 | 15 / 15 (1.000) |
| rust | related-crypto-material | 1.000 | 0.964 | 0.982 | 1.000 | 0.958 | 0.979 | 54 / 0 / 2 | 54 / 54 (1.000) |
| go | algorithm | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 133 / 0 / 0 | 102 / 133 (0.767) |
| go | certificate | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 4 / 0 / 0 | 4 / 4 (1.000) |
| go | protocol | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 10 / 0 / 0 | 10 / 10 (1.000) |
| go | related-crypto-material | 0.982 | 0.982 | 0.982 | 0.979 | 0.979 | 0.979 | 54 / 1 / 1 | 54 / 54 (1.000) |
| java | algorithm | 0.996 | 1.000 | 0.998 | 0.993 | 1.000 | 0.996 | 246 / 1 / 0 | 194 / 246 (0.789) |
| java | certificate | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 10 / 0 / 0 | 10 / 10 (1.000) |
| java | protocol | 0.667 | 1.000 | 0.800 | 0.667 | 1.000 | 0.800 | 2 / 1 / 0 | 2 / 2 (1.000) |
| java | related-crypto-material | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 1.000 | 91 / 0 / 0 | 91 / 91 (1.000) |

### Targets

Precision >= 0.90 and recall >= 0.85 in every cell ([METHODOLOGY.md](../METHODOLOGY.md#targets)). Each cell is `precision / recall` and its verdict; `n/a` has neither ground truth nor predictions.

#### crypto-finder, object level (headline)

| Language | algorithm | certificate | protocol | related-crypto-material | all types |
|---|---|---|---|---|---|
| python | 0.972 / 0.993 pass | 1.000 / 1.000 pass | 0.800 / 1.000 fail | 1.000 / 1.000 pass | 0.972 / 0.995 pass |
| javascript | 1.000 / 1.000 pass | 1.000 / 1.000 pass | 1.000 / 1.000 pass | 0.989 / 1.000 pass | 0.996 / 1.000 pass |
| rust | 0.975 / 1.000 pass | 1.000 / 1.000 pass | 0.882 / 1.000 fail | 1.000 / 0.958 pass | 0.974 / 0.987 pass |
| go | 1.000 / 1.000 pass | 1.000 / 1.000 pass | 1.000 / 1.000 pass | 0.979 / 0.979 pass | 0.993 / 0.993 pass |
| java | 0.993 / 1.000 pass | 1.000 / 1.000 pass | 0.667 / 1.000 fail | 1.000 / 1.000 pass | 0.991 / 1.000 pass |
| all languages | 0.989 / 0.998 pass | 1.000 / 1.000 pass | 0.884 / 1.000 fail | 0.994 / 0.991 pass | 0.986 / 0.996 pass |

26 of 30 cells pass.

#### crypto-finder, operation level

| Language | algorithm | certificate | protocol | related-crypto-material | all types |
|---|---|---|---|---|---|
| python | 0.980 / 0.995 pass | 1.000 / 1.000 pass | 0.800 / 1.000 fail | 1.000 / 1.000 pass | 0.980 / 0.997 pass |
| javascript | 1.000 / 1.000 pass | 1.000 / 1.000 pass | 1.000 / 1.000 pass | 0.989 / 1.000 pass | 0.997 / 1.000 pass |
| rust | 0.982 / 1.000 pass | 1.000 / 1.000 pass | 0.882 / 1.000 fail | 1.000 / 0.964 pass | 0.980 / 0.990 pass |
| go | 1.000 / 1.000 pass | 1.000 / 1.000 pass | 1.000 / 1.000 pass | 0.982 / 0.982 pass | 0.995 / 0.995 pass |
| java | 0.996 / 1.000 pass | 1.000 / 1.000 pass | 0.667 / 1.000 fail | 1.000 / 1.000 pass | 0.994 / 1.000 pass |
| all languages | 0.993 / 0.999 pass | 1.000 / 1.000 pass | 0.884 / 1.000 fail | 0.995 / 0.992 pass | 0.990 / 0.997 pass |

26 of 30 cells pass.

#### sonar-cryptography, object level (headline)

| Language | algorithm | certificate | protocol | related-crypto-material | all types |
|---|---|---|---|---|---|
| python | 1.000 / 0.158 fail | n/a / 0.000 fail | n/a / 0.000 fail | 0.786 / 0.177 fail | 0.917 / 0.156 fail |
| go | 1.000 / 0.452 fail | n/a / 0.000 fail | n/a / 0.000 fail | n/a / 0.000 fail | 1.000 / 0.276 fail |
| java | 0.950 / 0.270 fail | n/a / 0.000 fail | 1.000 / 0.500 fail | 0.026 / 0.014 fail | 0.500 / 0.181 fail |
| all languages | 0.981 / 0.273 fail | n/a / 0.000 fail | 1.000 / 0.050 fail | 0.226 / 0.066 fail | 0.728 / 0.197 fail |

0 of 20 cells pass.

#### sonar-cryptography, operation level

| Language | algorithm | certificate | protocol | related-crypto-material | all types |
|---|---|---|---|---|---|
| python | 1.000 / 0.119 fail | n/a / 0.000 fail | n/a / 0.000 fail | 0.786 / 0.141 fail | 0.921 / 0.119 fail |
| go | 1.000 / 0.368 fail | n/a / 0.000 fail | n/a / 0.000 fail | n/a / 0.000 fail | 1.000 / 0.243 fail |
| java | 0.970 / 0.260 fail | n/a / 0.000 fail | 1.000 / 0.500 fail | 0.026 / 0.011 fail | 0.623 / 0.189 fail |
| all languages | 0.986 / 0.236 fail | n/a / 0.000 fail | 1.000 / 0.050 fail | 0.226 / 0.054 fail | 0.777 / 0.177 fail |

0 of 20 cells pass.

#### cdxgen, object level (headline)

| Language | algorithm | certificate | protocol | related-crypto-material | all types |
|---|---|---|---|---|---|
| python | n/a / 0.000 fail | n/a / 0.000 fail | n/a / 0.000 fail | n/a / 0.000 fail | n/a / 0.000 fail |
| javascript | 1.000 / 0.137 fail | n/a / 0.000 fail | n/a / 0.000 fail | n/a / 0.000 fail | 1.000 / 0.090 fail |
| rust | 1.000 / 0.051 fail | n/a / 0.000 fail | n/a / 0.000 fail | 0.424 / 0.521 fail | 0.460 / 0.192 fail |
| go | 1.000 / 0.258 fail | 0.000 / 0.000 fail | 0.500 / 0.100 fail | 0.328 / 0.404 fail | 0.506 / 0.289 fail |
| java | n/a / 0.000 fail | n/a / 0.000 fail | n/a / 0.000 fail | n/a / 0.000 fail | n/a / 0.000 fail |
| all languages | 1.000 / 0.084 fail | 0.000 / 0.000 fail | 0.500 / 0.026 fail | 0.376 / 0.139 fail | 0.560 / 0.097 fail |

0 of 30 cells pass.

#### cdxgen, operation level

| Language | algorithm | certificate | protocol | related-crypto-material | all types |
|---|---|---|---|---|---|
| python | n/a / 0.000 fail | n/a / 0.000 fail | n/a / 0.000 fail | n/a / 0.000 fail | n/a / 0.000 fail |
| javascript | 1.000 / 0.122 fail | n/a / 0.000 fail | n/a / 0.000 fail | n/a / 0.000 fail | 1.000 / 0.086 fail |
| rust | 1.000 / 0.036 fail | n/a / 0.000 fail | n/a / 0.000 fail | 0.443 / 0.482 fail | 0.477 / 0.157 fail |
| go | 1.000 / 0.188 fail | 0.000 / 0.000 fail | 0.500 / 0.100 fail | 0.371 / 0.418 fail | 0.533 / 0.243 fail |
| java | n/a / 0.000 fail | n/a / 0.000 fail | n/a / 0.000 fail | n/a / 0.000 fail | n/a / 0.000 fail |
| all languages | 1.000 / 0.064 fail | 0.000 / 0.000 fail | 0.500 / 0.026 fail | 0.407 / 0.134 fail | 0.593 / 0.079 fail |

0 of 30 cells pass.

### Tool runs

- python crypto-finder: crypto-finder 1.11.1, 16 entries
- python sonar-cryptography: sonar-cryptography 1.7.0, 16 entries
- python cdxgen: cdxgen 13.6.0, 16 entries
- javascript crypto-finder: crypto-finder 1.11.1, 16 entries
- javascript cdxgen: cdxgen 13.6.0, 16 entries
- rust crypto-finder: crypto-finder 1.11.1, 15 entries
- rust cdxgen: cdxgen 13.6.0, 15 entries
- go crypto-finder: crypto-finder 1.11.1, 16 entries
- go sonar-cryptography: sonar-cryptography 1.7.0, 16 entries
- go cdxgen: cdxgen 13.6.0, 16 entries
- java crypto-finder: crypto-finder 1.11.1, 16 entries
- java sonar-cryptography: sonar-cryptography 1.7.0, 16 entries
- java cdxgen: cdxgen 13.6.0, 16 entries
