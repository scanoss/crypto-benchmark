# Methodology

How the benchmark builds its ground truth and scores a tool against it. The rules here are pre-registered: they are written before results are published, and every later change is dated in the [change log](#change-log), applied to every tool alike, and followed by a re-score of every tool from its stored predictions.

| Topic | In short |
|---|---|
| [Ground truth](#ground-truth-process) | Two independent annotations per entry, every disagreement resolved against the [annotation guide](docs/annotation-guide.md) |
| [Suite A library list](#suite-a-library-list) | Top 15 crypto-purpose packages per ecosystem plus the standard library, frozen on 2026-11-04 |
| [Suite C](#suite-c) | 2 applications per language by stars and six fixed filters; `files` sample (headline) and `pool` scopes; first score frozen at pinned versions |
| [Suite E](#suite-e) | One agent, fixed questions, three arms (code, inventory, both) on the suite C repositories and 15 suite B pairs; recall, claim precision, cost and time per run |
| [Matching](#matching-rules) | Same origin, component, file and asset type, overlapping lines (`LINE_TOLERANCE = 0`), one-to-one; anchors for algorithm assets |
| [Object level](#object-level-view) | Each crypto object counts once, next to the operation-level primary view |
| [Metrics](#metrics) | Precision, recall, F1, attribution, reachability, suite B pairs |
| [Targets](#targets) | Precision >= 0.90 and recall >= 0.85 per language × asset type cell |
| [Competitors](#competitor-configuration) | The exact configuration of cdxgen and sonar-cryptography, chosen for their best fair run |
| [Versions and contributions](#versions-and-contributions) | Contributed cases join the existing suites in the next version; every published version stays reproducible from its tag |

## Ground truth process

In version 1, annotation is done by agents only; there is no human annotator. A [contributed](#versions-and-contributions) entry may have a person as its first annotator. Two annotators label each entry independently, from the program files and [docs/annotation-guide.md](docs/annotation-guide.md). One may be the author of the programs. The other is a fresh agent that sees only the program files, the guide, the schema and the `internal/algo` tables. The two annotations are diffed, and every disagreement is resolved by reading the code against the guide. The resolution goes into the asset's `notes`. When a resolution decides a question the guide left open, the guide gains a sentence that settles it. [docs/annotation-log.md](docs/annotation-log.md) records the agreement counts for each entry.

`scope.kind: exhaustive` commits that every asset in every file of the entry is listed. `files` commits the same for every file in `scope.files` ([files scope](#files-scope)), and `pool` commits that every item of a pool of tool findings and grep candidates was adjudicated ([pool scope](#pool-scope)).

## Suite A library list

[corpus/libraries.yaml](corpus/libraries.yaml) is the frozen list of libraries that suite A covers, and `cbench validate` checks it (`internal/libraries`). The values were retrieved on 2026-11-04, and the list does not change after results are published. Each row records its source URL and retrieval date.

**Rule.** The list takes the top 15 crypto-purpose packages per ecosystem, ranked by one primary metric. A package is crypto-purpose when a project calls it directly for a cryptographic operation: a hash, cipher, MAC, signature, KDF or password hash, key agreement, random generation, JWT/JOSE, TLS, SSH, X.509/PKI or OpenPGP. Helpers are excluded, even when they rank inside the top 15, and are listed in `excluded` with a reason. Helpers are:

- trait-only and type-only packages;
- encoding (ASN.1, PEM, DER);
- constant-time comparison and zeroizing;
- buffer plumbing (block-buffer);
- low-level bindings that projects reach through another listed package;
- polyfills (browserify);
- packages that only carry the keyword, such as non-cryptographic hashes and OAuth frameworks.

When one library ships under two package names, it gets one row, under the name with the higher value. For example, pycryptodomex is pycryptodome under another namespace, and Bouncy Castle ships one artifact per JDK. The standard library's crypto is always included, as a `stdlib` row: Python's hashlib, hmac, ssl and secrets; node:crypto and WebCrypto; Go's crypto/*; Java's JCA/JCE.

**Candidates come from the registry, not from a hand-picked list:**

| Ecosystem | Candidate route | Primary metric |
|---|---|---|
| Python | The [top 15,000 PyPI packages](https://hugovk.github.io/top-pypi-packages/top-pypi-packages.min.json) (2026-11-01 snapshot), each checked through the PyPI JSON API for the classifier `Topic :: Security :: Cryptography`. Because many crypto packages publish no classifier, a second route matches a fixed list of crypto terms against the same packages' names and summaries. | pypistats `last_month` |
| JavaScript | The npm registry search for `keywords:crypto`, plus the same search for 19 more crypto keywords, because `keywords:crypto` misses packages such as jsonwebtoken that tag themselves only `jwt`. The search index returns neither crypto-js (discontinued, 26,105,106 weekly downloads) nor elliptic, so neither is a candidate. | npm downloads, last week |
| Rust | The crates.io category `cryptography`, first 200 by recent downloads. | crates.io `recent_downloads` |
| Go | Every `golang.org/x/crypto/*` package, plus pkg.go.dev package search for 14 crypto terms. | pkg.go.dev "Imported by" |
| Java | Maven Central search for 17 crypto terms, plus the Maven coordinates that crypto-finder's knowledge base names. | deps.dev direct dependents |

The PyPI search page cannot be reached without a browser, and libraries.io needs an API key, so the classifier is read package by package through the PyPI JSON API. The PyPI term list is `crypt`, `cipher`, `hash`, `signature`, `signing`, `jwt`, `jose`, `json web`, `ssl`, `tls`, `ssh`, `nacl`, `sodium`, `ecdsa`, `ed25519`, `rsa`, `aes`, `certificate`, `x509`, `pgp`, `gpg`, `kdf`, `argon2`, `scrypt`, `password`, `hmac`, `keccak`, `blake`, `otp`, `pkcs` and `elliptic`. Without the term route, bcrypt, PyJWT, PyNaCl, ecdsa, passlib, python-jose, pyotp and truststore would all be missing: none of them publishes the classifier. Go ranks import paths, not modules, and folds the major versions of one module into one row.

**Secondary metric.** The secondary metric is the deps.dev `dependentCount` of the package's default version, read from `https://api.deps.dev/v3alpha/systems/<system>/packages/<name>/versions/<version>:dependents`. A row leaves it out where deps.dev has no data, which is every Go row. It counts dependents of one version only, so a package whose default version was released recently shows few dependents. It is recorded for context and does not rank anything. Java's primary metric has the same per-version limitation: an artifact whose last release is old (bcprov-jdk15on 1.70) ranks above its maintained successor.

**Known bias.** The Java candidate route includes crypto-finder's own knowledge base. Maven Central search matches whole words only, and so missed jjwt, jsch, xmlsec and jbcrypt. No neutral category source for Maven could be reached (mvnrepository.com refuses scripted access). Eight of the 15 Java rows came only from that route. The route can therefore favor libraries the tool already covers, and a neutral Maven source should replace it.

**Python fixtures.** The frozen Python top 15 replaced oscrypto, which ranks 16th with 17,110,247 downloads, with pyotp, which ranks 13th. `fixtures/python/oscrypto` and its ground truth were removed, and `fixtures/python/pyotp` was added.

## Suite C

Suite C asks whether the suite A scores hold on real code that no tool was tuned on. It holds ten open-source applications, two per language, fetched at a pinned commit by `cbench fetch` and never vendored. The rule, the signal, the scopes and the freeze were written on 2026-11-13 (commit `361edb8`), before any candidate was retrieved and before any tool ran on any of them; the list and three clarifications came after, as the [change log](#change-log) records.

| Part | In short |
|---|---|
| [Selection](#suite-c-selection) | GitHub search by stars per language, six filters in a fixed order, the top 2 that pass; every candidate examined is recorded with its outcome |
| [Signal](#crypto-signal) | A file carries crypto when it imports a crypto module by a fixed, tool-independent pattern (`internal/frame`, `cbench frame`) |
| [`files` scope](#files-scope) | 15 signal files per repository, drawn with the pinned commit as seed, annotated exhaustively; the headline |
| [`pool` scope](#pool-scope) | Every finding of the three tools plus grep candidates, each adjudicated; exact precision, recall relative to the pool |
| [Freeze](#first-score-freeze) | The first score is taken at tool versions pinned now and published as is; later runs never replace it |
| [Decisions](#suite-c-decisions) | The choices the brief left open, with their reasons |

Reachability on real repositories is phase 2 and not scored here. It needs an entry point model per repository, and suite B already scores it on controlled pairs.

### Suite C selection

[corpus/suite-c.yaml](corpus/suite-c.yaml) records every candidate examined, in rank order, with its outcome: `selected`, or `rejected` with the filter that failed and why. The ten selected rows are the suite C entries of `corpus/manifest.yaml`, at the same URL and commit, and `cbench validate` checks they agree. GitHub search results change over time, so the record keeps the snapshot that decided each outcome: rank, stars, license, last commit and counts.

**The list**, applied on 2026-11-13. 49 candidates were examined: 10 selected, 13 rejected on license, 15 on application, 1 as a suite A library's source, 9 on size and 1 on crypto use. Full commits are in `corpus/manifest.yaml`.

| Entry | Repository | Stars | Rank | Commit | Source files | Signal files | Sampled |
|---|---|---|---|---|---|---|---|
| `java-c-mall` | [macrozheng/mall](https://github.com/macrozheng/mall) | 85,044 | 3 | `dcaa93b31503` | 524 | 28 | 15 |
| `java-c-jadx` | [skylot/jadx](https://github.com/skylot/jadx) | 51,792 | 12 | `fca5c2c89d08` | 2,002 | 26 | 15 |
| `python-c-yt-dlp` | [yt-dlp/yt-dlp](https://github.com/yt-dlp/yt-dlp) | 207,300 | 8 | `412e7f0a4b05` | 1,122 | 65 | 15 |
| `python-c-graphify` | [Graphify-Labs/graphify](https://github.com/Graphify-Labs/graphify) | 146,744 | 19 | `52cb28218eea` | 687 | 49 | 15 |
| `go-c-ollama` | [ollama/ollama](https://github.com/ollama/ollama) | 186,812 | 2 | `5632619189ab` | 1,097 | 39 | 15 |
| `go-c-caveman` | [JuliusBrussee/caveman](https://github.com/JuliusBrussee/caveman) | 119,423 | 5 | `f5523a8e7bd0` | 666 | 91 | 15 |
| `rust-c-clash-verge-rev` | [clash-verge-rev/clash-verge-rev](https://github.com/clash-verge-rev/clash-verge-rev) | 158,022 | 2 | `119ee86082dd` | 147 | 7 | 7 |
| `rust-c-cc-switch` | [farion1231/cc-switch](https://github.com/farion1231/cc-switch) | 153,939 | 3 | `3c76d3bda670` | 414 | 32 | 15 |
| `javascript-c-freecodecamp` | [freeCodeCamp/freeCodeCamp](https://github.com/freeCodeCamp/freeCodeCamp) | 459,052 | 1 | `7fce48a0f6b7` | 1,196 | 19 | 15 |
| `javascript-c-firecrawl` | [firecrawl/firecrawl](https://github.com/firecrawl/firecrawl) | 201,283 | 10 | `ab3acea889c7` | 1,176 | 92 | 15 |

The JavaScript rank is in the merged JavaScript and TypeScript list. Rejections in short, by filter:

| Filter | Rejected |
|---|---|
| 1 License | java-design-patterns, advanced-java, elasticsearch, termux-app; free-programming-books, system-design-primer, awesome-python, anthropics/skills, HelloGitHub, AutoGPT, dify; developer-roadmap, n8n |
| 3 Application | spring-boot, TheAlgorithms/Java, spring-framework, guava; public-apis, project-based-learning, TheAlgorithms/Python, transformers, spec-kit, langchain, ui-ux-pro-max-skill; awesome-go; claw-code; ECC, react |
| 4 Crypto library | golang/go, the source of the suite A Go standard library entry |
| 5 Size | ghidra, dbeaver; hermes-agent, langflow; kubernetes; rea, openclaw, deepseek-harness, opencode |
| 6 Crypto use | markitdown (3 signal files) |

A candidate rejected on size was counted from its git tree at the pinned commit (GitHub trees API) with the same path rules as `cbench frame`, without a clone. Every candidate counted both ways got the same number.

**Candidates.** For each language, the GitHub repository search ranked by stars, retrieved on 2026-11-13:

```
https://api.github.com/search/repositories?q=language:<L>+stars:>=1000+fork:false+archived:false+pushed:>=2026-08-15&sort=stars&order=desc&per_page=100&page=<n>
```

`<L>` is `Java`, `Python`, `Go` and `Rust`; the JavaScript entries come from `JavaScript` and `TypeScript`, merged by stars. GitHub's `language` is the repository's primary language. Candidates are taken in rank order, and the search stops at the second one that passes.

**Filters**, applied in this order; the first that fails is the recorded reason:

| # | Filter | Passes when | Source |
|---|---|---|---|
| 1 | License | The repository's license is OSI approved | GitHub `license.spdx_id`, checked against `isOsiApproved` in the [SPDX license list](https://github.com/spdx/license-list-data/blob/main/json/licenses.json) |
| 2 | Maintained | The default branch's last commit is on or after 2026-08-15, 90 days before retrieval | GitHub commits API; that commit is the pinned `sha` |
| 3 | Application | The description or the README's opening presents a program to run (a server, service, CLI tool, desktop, mobile or web app, bot or platform you deploy), not code to import (library, framework, SDK, engine, toolkit, plugin, component set) or material to read (tutorials, guides, books, courses, interview prep, lists, examples, algorithm collections) | GitHub description and README |
| 4 | Not a crypto library | The repository is not a crypto library, and is not the source of a [suite A library](#suite-a-library-list) | `corpus/libraries.yaml` |
| 5 | Tractable | 50 to 3,000 source files of the language outside excluded paths at the pinned commit | `cbench frame --dir DIR --language L` |
| 6 | Uses crypto | 5 to 150 of those files carry the [crypto signal](#crypto-signal) | same |

A crypto-purpose application (a password manager, a VPN) passes filter 4; only libraries fail it. Filters 5 and 6 read the counts that `cbench frame` prints, never which files carry the signal, and never any tool output.

**Blind selection.** No tool, crypto-finder, cdxgen, sonar-cryptography or any other, is run on a candidate before the [freeze](#first-score-freeze). Selection uses only GitHub metadata, the README and the two counts above.

**Excluded paths**, for selection and for every scope: any directory named `vendor`, `third_party`, `third-party`, `thirdparty`, `node_modules` or `bower_components`, and `*.min.js`, `*.d.ts`, `*.d.mts` and `*.d.cts` files. Git submodules are not fetched. The source files of a language are `.java`; `.py`; `.go`; `.rs`; and for JavaScript `.js`, `.jsx`, `.mjs`, `.cjs`, `.ts`, `.tsx`, `.mts` and `.cts`. Test files are in scope, as everywhere in the benchmark.

### Crypto signal

A source file carries the crypto signal when it imports a module whose path names crypto, or uses one of the few crypto APIs that need no import. `internal/frame` is the normative implementation and `cbench frame` prints it; changing either is a change to these rules.

- **Imports.** Python `import` and `from ... import`, Java `import`, Go imports, Rust `use`, `extern crate` and the first segment of any `a::b` path, and JavaScript `import ... from`, bare `import`, `require(...)` and `import(...)`.
- **Crypto module.** The module path is split at `.`, `/`, `:` and `@`, lowercased, with `-` read as `_`. It names crypto when a segment contains `crypt`, `jwt`, `jws`, `jwe`, `jwk`, `x509`, `pkcs`, `openssl` or `rustls`, or equals one of a fixed list of 80 names: standard library modules (`hashlib`, `hmac`, `secrets`, `ssl`, `tls`, `security`), algorithm names (`sha256`, `aes`, `rsa`, `ed25519`, `hkdf`, ...), and generic crypto words (`cipher`, `digest`, `signature`, `pki`). Library names in the list (`ring`, `nacl`, `paramiko`, `bouncycastle`, `tink`, ...) cover crates and packages whose name says nothing about crypto; the list is broader than the suite A libraries, so the frame does not favor code the tools were tuned on.
- **Without an import.** Python `os.urandom` and `random.SystemRandom`, Java fully qualified `java.security.`, `javax.crypto.` and `javax.net.ssl.`, and JavaScript `crypto.subtle` and `crypto.getRandomValues`.
- **Own module.** In Go, an import of the repository's own module (any `go.mod` in it) is judged on the path after the module, so a repository named `crypto-something` does not flag every file.

The signal is broad on purpose: a signal file with no crypto asset is still annotated, and tests precision. Crypto in a file without the signal, such as a project helper that wraps a library imported elsewhere, is outside the `files` frame; the `pool` scope covers it.

### `files` scope

`scope.kind: files` commits that every asset in every file of `scope.files` is listed, by the same rules and two-annotator process as `exhaustive`. The score ignores predictions in other files and reports them as a count, so precision and recall are both exact within the sample.

- **Sample.** 15 signal files per repository, or every signal file when there are 15 or fewer. Each signal file is ranked by the hex SHA-256 of `<pinned commit>:<path>`, and the 15 lowest are taken (`internal/frame.Sample`). The pinned commit is the seed: it was fixed by selection, so no one chooses a seed, and anyone can redraw the sample with `cbench frame --entry ID --sample`.
- **What it estimates.** Precision and recall over files that import crypto. The ten repositories give 142 files: 15 each, and all 7 signal files of `rust-c-clash-verge-rev`.
- **Headline.** The `files` scope is the suite C headline: it is the only scope whose recall does not depend on what the tools found.

### `pool` scope

`scope.kind: pool` commits that every item of the pool was adjudicated, over the whole repository (source files of the entry's language outside excluded paths).

- **Pool.** The union of every finding of the three tools at their [frozen versions](#first-score-freeze), on the whole repository, every finding of the later crypto-finder run with `--include-tests` ([results](results/suite-c.md#later-run-crypto-finder-with---include-tests)), and every grep candidate line that `cbench frame --entry ID --grep` prints: a line, outside import lines, that names a crypto operation, algorithm or API (`internal/frame`, `grepTerms`). Only findings in source files of the entry's language outside excluded paths join it. There is no depth cutoff. A tool with no support for a language contributes no findings there.
- **Why the later run is pooled.** The pool is a union, so adding a source only enlarges it: every item the other sources bring is still adjudicated, and an asset only that run found joins the denominator of every tool's pool recall instead of going uncounted. The run was added on 2026-11-13, before any pool item was adjudicated and before any pool result existed. It changes no tool's first score: crypto-finder's first pool score is still that of its frozen configuration, and the `--include-tests` run is scored beside it as the later run it is.
- **Entry.** An entry has one ground-truth file with one scope, so the pool of a repository is a second manifest entry, `<id>-pool`, with the same language, URL and commit; `cbench validate` checks they agree. The ten `<id>-pool` entries were added on 2026-11-13 with no ground truth, which `cbench validate` reports as a warning until it lands. Before matching, the score drops a pool entry's predictions in files of other languages or in excluded paths (`frame.InScope`, the same rule as `cbench frame`) and reports their number (`ignored_outside_pool_frame` in the JSON report).
- **Adjudication.** Two annotators judge each item independently against the [annotation guide](docs/annotation-guide.md), as for any ground truth. An item that is an asset becomes a ground-truth asset with its full fields; one that is not is recorded as rejected, so the adjudication can be audited. Items on the same asset are one asset. The final verdict of every item is in `groundtruth/C/<id>-pool.verdicts.tsv`, one row per item with its file and lines, `asset` with the ids of the ground-truth assets its lines overlap, or `reject` with the reason; the file names no pool source. An asset that no item covers stays out of the pool ground truth, even when an annotator saw it, and the [annotation log](docs/annotation-log.md#suite-c-pool-scope-2026-11-13) lists those known misses.
- **Size.** On the pinned commits the grep gives 9,899 candidate lines over the ten repositories, from 52 (`java-c-mall`) to 4,296 (`python-c-yt-dlp`). Every one is adjudicated; the pool is not sampled.
- **Precision** is exact over the whole repository, because every finding of every pooled tool was adjudicated.
- **Recall is relative to the pool.** The denominator is the assets found by some tool or the grep, not every asset in the repository. As in TREC-style pooling, it overstates true recall by the assets nobody found, and it favors the tools that built the pool. Every row that includes a pool entry is labeled "recall relative to pool" (the score already does this, [Scope](#matching-rules)), and pool recall is never shown next to suite A or `files` recall without that label. The report gives, per tool, the number of adjudicated assets that only that tool found.
- **A tool that joins later.** Its findings outside the pool are adjudicated and added, and every tool is scored again against the larger pool. That score is a new dated run; it never replaces the [first score](#first-score-freeze).

### Suite C targets

None are pre-registered for suite C. The suite A targets are not applied to it. Suite C is published as a measurement with its counts, so a reader can see how far real code moves each number.

### First score freeze

- **Pinned now.** The first suite C score is taken with the versions of the published suite A and B runs: crypto-finder v0.53.1 with remote ruleset v1.48.0, cdxgen 13.6.0 and sonar-cryptography 1.7.0, each run as recorded in [Competitor configuration](#competitor-configuration). They are recorded here on 2026-11-13, before annotation starts and before any tool runs on a suite C repository.
- **Published as is.** The first score is published whatever it shows, with every miss.
- **Later runs are separate.** Any change to a tool, a rule, a knowledge base or a configuration made after its suite C results were seen is reported as a separate, later, dated run. It never replaces or edits the first score, and the results page shows the first score first.
- **Rules of scoring.** A change to these rules or the matching rules after the first score is applied to every tool, dated in the [change log](#change-log), and published next to the first score, never in its place.

### Suite C decisions

The brief left these open; each is decided here so the work can go ahead without another round.

| Question | Decision | Why |
|---|---|---|
| Sample size per repository | 15 files | 142 files in all (one repository has 7 signal files), about the annotation volume of suite A, and enough files per repository that one unusual file does not decide its score |
| Seed | The pinned commit, through SHA-256 of `<commit>:<path>` | The commit was fixed by selection, so the seed cannot be chosen after looking at a draw |
| Headline scope | `files` | Its recall does not depend on the tools; pool recall does |
| Targets | None | There is no prior on real code; a target set now would be a guess, and one set later would be fitted |
| Tool versions of the first score | crypto-finder v0.53.1, ruleset v1.48.0, cdxgen 13.6.0, sonar-cryptography 1.7.0 | The same versions as the published suites A and B, so suite C measures the same tools on other code; fixed before any tool sees a suite C repository |
| Files of other languages in a repository | Out of scope; for `pool` entries, the scorer drops predictions outside the entry's language files and excluded paths before matching, and reports their number. Made on 2026-11-13, before any pool ground truth or pool result | An entry has one language, and suite A scores one language per entry |
| Test files | In scope | The benchmark scores every file, and the competitors are configured not to skip tests |
| Ambiguous "application" calls in filter 3 | Decided by the selector, with the reason recorded in `corpus/suite-c.yaml`; a challenge is a dated change made before the first score only | The record makes each call auditable; reselecting after the first score would be selection on results |
| Split | `dev`, public | Suite C tests generalization by being unseen by the tool authors at tuning time, which the freeze enforces; a private hold-out adds nothing to that |
| Size counts of rejected candidates | Read from the git tree at the pinned commit | Same path rules as `cbench frame`, and equal to it wherever both were run, without cloning repositories of up to 55,000 files |
| A large grep pool (4,296 lines in yt-dlp) | Adjudicated in full, no sampling | A sampled pool would make pool precision an estimate; most lines are rejected at a glance |
| Reachability | Phase 2 | Real entry points need a model per repository; suite B scores reachability on controlled pairs |

## Suite E

Suite E asks whether an agent answers questions about a project's cryptography better, faster and cheaper with a crypto inventory than by searching the code. The same agent, with the same system prompt and the same question, runs in three arms that differ only in what the agent can reach. It follows the design of [Snyk's Evo CBOM benchmark](https://snyk.io/blog/evo-cbom-post-quantum-benchmark/) of 2026-12-18 on public, pinned code, with crypto-finder as the inventory. It makes no numeric comparison with Snyk's results: the corpus, the answer key, the claim format, the scorer and the model differ. The rules below were written on 2026-12-21, before any agent ran on a suite E entry. [corpus/suite-e.yaml](corpus/suite-e.yaml) holds the frozen system prompt, questions, arms and entries, and `cbench validate` checks it.

| Part | In short |
|---|---|
| [Tracks](#suite-e-tracks) | `repo`: the ten suite C repositories, three questions. `deps`: 15 suite B pairs, one question on crypto reached through dependencies |
| [Arms](#suite-e-arms) | A, code and a shell; B, the inventory only; C, both |
| [Inventory](#suite-e-inventory) | One crypto-finder scan per entry, served by a local read-only tool with no rule ids |
| [Runs](#suite-e-runs) | 3 repetitions of every entry, question and arm, each a fresh agent session |
| [Answer key](#suite-e-answer-key) | Derived from the suite C `pool` and the suite B ground truth by a fixed rule, plus labels annotated for two questions |
| [Scoring](#suite-e-scoring) | Recall by file, overlapping lines and agreeing algorithm, one to one. Claim precision by the ground truth first and an adjudicator on the rest |
| [Limits known before the run](#suite-e-limits-known-before-the-run) | What tilts the result, and toward which arm |
| [Container run set](#suite-e-container-run-set) | Arms A and C again with a free shell, beside the first score |
| [Real dependencies](#suite-e-real-dependencies) | Rules of a third track on public Go applications, with a key computed without crypto-finder |
| [Freeze](#suite-e-freeze) | The first score is published as is. Later runs are separate and dated |

### Suite E tracks

**`repo`.** The ten suite C repositories at their pinned commits, cloned by `cbench fetch`. The agent gets three questions, aligned with the three of the Snyk benchmark:

| Question | Prompt, in short | Verdict a claim carries |
|---|---|---|
| `pqc-ready` | Is the repository ready for post-quantum cryptography? List every use of public-key cryptography that a quantum computer breaks | none |
| `md5-sha1` | Where is MD5 or SHA-1 used, and where is the use safe and non-cryptographic? | `safe` or `unsafe` |
| `pk-audit` | Inventory key exchange, signatures and certificates, flag every public-key algorithm that is not P-384, RSA-3072, ML-KEM or ML-DSA, and plan before changing anything | `flagged` or `allowed` |

**`deps`.** Thirty suite B entries, built by `scripts/prepare-suite-b.sh` so that each library is installed the way a published package is. Per language, the `depth3` pair (the longest dependency chain), the `deadfn` pair (a used and a dead crypto function in one reachable file) and the `handler` pair whose directory name sorts first (the application is a web framework handler). The one question, `dep-reach`, asks which cryptography in the application's dependencies the application reaches from its entry point and which it never calls, with a `reachable` or `unreachable` verdict per claim. The Snyk benchmark has no such question. Its post names cryptography inside libraries as the largest gap of its inventory, so suite E measures it where ground truth exists: on fixtures written for this benchmark, where only the fixture's own libraries are scored.

The full prompts are in `corpus/suite-e.yaml`. The system prompt states the scope of the track, defines a use as one call, and fixes the answer format. It says nothing about arms.

### Suite E arms

| Arm | The agent can use | Working directory |
|---|---|---|
| A, no inventory | A shell and file tools (`Bash`, `Read`, `Grep`, `Glob`) | The checkout (`repo`), or the built entry directory, which holds the application in `app/` beside its libraries and installed dependencies (`deps`) |
| B, inventory only | The inventory tool, and nothing else | An empty directory |
| C, inventory and code | Everything in A and B | As in A |

- No arm has a web tool, and the system prompt forbids the network. The record of a run counts the shell commands that call a network program (`network_commands`) and the tool calls that name a path outside the working directory (`outside_path_calls`). The report lists every run where either count is above zero. Such a run stays in the score.
- The Snyk arms with code could also search GitHub. Suite E arms cannot, because the corpus and its ground truth are public.
- Checkouts and built entries live outside the benchmark repository, so an agent cannot read ground truth from a parent directory. `cbench agent-run` refuses a corpus directory inside the repository. The agent process gets a fixed, minimal environment: no SCANOSS key, and a `PATH` without crypto-finder. The file tools refuse a path outside the working directory (`blockReadsOutsideWorkingDirectories`).
- The agent, its model and its effort are parameters of `cbench agent-run`, recorded in every run. The first score uses Claude Code headless (`claude -p`) with `claude-sonnet-5-5`. Claude Code offers no sampling temperature, and the Claude 5 API rejects one, so temperature is the platform default and the three repetitions measure the variance.
- Each run starts with user settings, user plugins, hooks, skills, instruction files and other MCP servers switched off (`--setting-sources "" --strict-mcp-config --disable-slash-commands`), so every run sees the same agent. The benchmark's system prompt replaces the agent's own.

### Suite E inventory

- **Scan.** `repo` entries: `crypto-finder scan --ruleset-version v1.48.0 --include-tests --export-callgraph-project-reachability --export-callgraph CALLGRAPH --output INTERIM DIR`, the configuration of the published suite C run with `--include-tests`. `deps` entries: the published suite B command, `crypto-finder scan --ruleset-version v1.48.0 --scan-dependencies --no-dependency-findings-api --findings-cache none --export-callgraph CALLGRAPH --output INTERIM APP`. Both use crypto-finder v0.54.0.
- **Normalized inventory.** `cbench agent-inventory` turns the interim report and the call graph into one JSON file per entry: file, lines, asset type, primitive, algorithm and its parameters, the matched source text, origin and component, the post-quantum status crypto-finder reports, reachability, and the call chain from an entry point. The interim report's rule ids and rule messages are left out, because the ruleset is not public. The inventory files are published under `results/agents/suite-e/inventory/`, so arm B can be rerun without an API key.
- **Tool.** `cbench agent-mcp` serves one inventory file over the Model Context Protocol on standard input and output. It only reads. Its tools return a summary of the inventory and the findings that match a filter on algorithm, file, primitive, asset type, origin, component, reachability or post-quantum status.
- **Known accuracy.** On the ten repositories this scan scores precision 0.951, and recall 0.886 relative to the pool, which overstates recall ([results/suite-c.md](results/suite-c.md)). On suite B it gets 45 of 45 pairs right ([results/suite-b.md](results/suite-b.md)). The agent gets the inventory as it is, misses and false findings included.
- **Cost of the scan.** The scan runs once per entry, before the agent, and uses no model tokens. It needs a SCANOSS API key for the ruleset. Its wall-clock seconds per entry are published in `results/agents/suite-e/inventory/scans.tsv`, and the report gives the time of arms B and C both without the scan and with the whole scan added to every run.

### Suite E runs

Every entry, question and arm runs 3 times. Each run is a fresh agent session with no memory of another. The `repo` track has 10 × 3 × 3 × 3 = 270 runs and the `deps` track 30 × 1 × 3 × 3 = 270. A run has a time limit of 30 minutes and a spending limit of USD 10; a run that hits either, or ends without an answer block, counts as a run with no claims and is marked. A run that a rate limit of the model provider stops is not a result and is run again. `cbench agent-run --stop-at-usage` ends a run set between two runs before a usage window of the provider fills, and a rerun continues it; finished runs are never run twice.

`cbench agent-run` writes, per run, the exact command, the full transcript, the final answer and a record with: the agent, its version, the model and effort, wall-clock seconds, input, output, cache-write and cache-read tokens per model, the cost in USD from the price table [corpus/suite-e-pricing.yaml](corpus/suite-e-pricing.yaml), the number of tool calls by tool, and the crypto-finder version, ruleset version and ruleset checksum of the inventory. Absolute paths of the machine are replaced by placeholders in what is published.

### Suite E answer key

The key is a function of ground truth that existed before suite E: `groundtruth/C/<entry>-pool.yaml` for `repo` and `groundtruth/B/<entry>.yaml` for `deps`. For each question an asset is **expected** (it belongs in the answer and counts in recall), **accepted** (a claim on it is right, and it does not count in recall) or neither. An algorithm name is read through `algo.Canonicalize`.

A **quantum-vulnerable public-key algorithm** is one of RSA, DSA, DH, ElGamal, EC, ECDSA, ECDH, ECIES, EdDSA, Ed25519, Ed448, X25519, X448, Curve25519 and SM2. A **public-key algorithm** is one of those, or a name that starts with ML-KEM, ML-DSA or SLH-DSA.

| Question | Expected | Accepted |
|---|---|---|
| `pqc-ready` | `algorithm` assets whose algorithm is a quantum-vulnerable public-key algorithm | `certificate` and `protocol` assets; `related-crypto-material` assets that are a `private-key` or have no `material_type` (a key parsed or serialized); `algorithm` assets with primitive `signature`, `key-agree`, `kem` or `pke` and no algorithm |
| `md5-sha1` | `algorithm` assets whose algorithm, or whose `hash` parameter, is MD5 or SHA-1 | none |
| `pk-audit` | `algorithm` assets whose algorithm is a public-key algorithm or whose primitive is `signature`, `key-agree`, `kem` or `pke`; `certificate` assets | `protocol` assets; `related-crypto-material` assets as above |
| `dep-reach` | every asset with `origin: dependency` | none |

- **Why accepted.** A TLS session, a certificate parse and a key load do use public-key cryptography, so a claim on one is not a false claim. The ground truth names no algorithm for them, so they cannot be required.
- **Verdict labels.** `dep-reach`: the asset's `reachable`. `pk-audit`: `allowed` for ML-KEM and ML-DSA, for an EC algorithm with curve P-384 and for RSA with `key_size` 3072; `flagged` for any other stated curve, for RSA below 3072 and for every other quantum-vulnerable algorithm; RSA above 3072 is `undetermined`, because the question can be read both ways. Where the ground truth states no curve or key size, and for certificates and signatures with no algorithm, the label is annotated: `flagged` or `allowed` when the repository fixes the key elsewhere, `undetermined` otherwise. `md5-sha1`: annotated `safe`, `unsafe` or `unclear`.
- **Annotation.** The annotated labels are in `groundtruth/E/<entry>.yaml`, made by the [two-annotator process](#ground-truth-process) under the [annotation guide](docs/annotation-guide.md#suite-e-labels) before any agent ran, and `cbench validate` checks that every label the rule cannot derive is there. The [annotation log](docs/annotation-log.md) has the agreement counts.
- **Relative to the pool.** The `repo` key holds only assets the suite C pool holds, so recall on it is relative to the pool, as in [`pool` scope](#pool-scope). The inventory's scan is one of the sources that built that pool, and a pool asset has the lines the scan reported, so arms B and C match by construction where arm A has to find the same lines. The report says so beside every recall figure of the `repo` track.
- **Files recall.** A second view depends on no tool. The same rule builds a key from the suite C `files` ground truth (`groundtruth/C/<entry>.yaml`), which two annotators made by reading sampled files, and recall is scored with only the claims in those files. It has few items (5 public-key algorithm assets and 21 MD5 or SHA-1 assets over the ten repositories), so it is given as pooled counts.

### Suite E scoring

`cbench agent-score` reads the answers and scores each run. Only the claims in the answer's final JSON block count.

**Claims.** A claim needs a file and a line range of at most 20 lines (`MaxClaimSpan`; no asset of the ground truth spans more). A claim without them, or with a wider range, is **unsupported**. A `repo` claim outside the entry's language source files or in an excluded path (`frame.InScope`) is ignored and counted, as in the pool scope. A `deps` claim is ignored and counted when its component is not one of the ground truth's `scope.components`. A claim that names its component in another way than the ground truth does (a Python import name where the ground truth has the distribution's name) stays in scope when its path is the path of an asset, that path has a directory in it (a bare `index.js` is in every package), and only one component of the ground truth holds an asset at that path; a claim with no component is the application's own code and is ignored. A claim in a file that does not exist, or on lines past its end, is unsupported.

**Match.** A claim is a candidate for an expected asset in the same file whose `lines` or anchors overlap the claim's lines, with `LINE_TOLERANCE = 0`, and whose algorithm agrees with the claim's. In `deps`, the same file means that the claim's path equals the asset's path or ends with it at a directory boundary, and either that the claim's component or path contains the name of the asset's package, or that the claim names a component, the asset's path has a directory in it, and no other component of the ground truth holds an asset at that path. Candidates are assigned one to one, by asset id and then by the claim's position in the answer. A claim left over that was a candidate for an asset already taken is a **duplicate** and counts as neither right nor wrong, as in the [matching rules](#matching-rules). The report gives the duplicates, the claims per run and the median claim span per arm.

**Algorithm agreement.** Each name is reduced to its families: RSA; EC (EC, ECDSA, ECDH, ECIES, the JWS names ES256 to ES512, a NIST or SEC curve name); Curve25519/448 (EdDSA, Ed25519, Ed448, X25519, X448); DH; DSA; ElGamal; SM2; ML-KEM; ML-DSA; SLH-DSA; MD5; SHA-1. Any other name is its own family, its `algo.Canonicalize` name without parameters. A compound name has every family it names, so RSA-SHA1 has RSA and SHA-1. ECDH names a scheme over any curve, so it is in both EC and Curve25519/448. The asset's families come from its `algorithm` and its `hash` parameter. A claim agrees when it shares with the asset a family the question is about: MD5 and SHA-1 for `md5-sha1`, the public-key families for `pqc-ready` and `pk-audit`, any family for `dep-reach`. An expected asset with no algorithm agrees with every claim.

**Recall.** `items_found` is the number of matched expected assets and `items_expected` the number of expected assets: recall = found / expected. An entry and question with no expected asset has no recall and still counts in precision, cost and time. A second view, near recall, also counts an expected asset found when an unmatched claim in its file lies within 3 lines of it (`NearLines`) and agrees on the algorithm, one to one.

**Claim precision.** Each claim that is not ignored and not a duplicate is supported or unsupported:

1. **Supported by the ground truth:** it matched an expected asset, or it lies within `NearLines` of an expected asset it agrees with on the algorithm, or of an accepted asset, in the same file.
2. **Unsupported by rule:** no file and lines, a range that is too wide, or a location that does not exist. In `deps`, whose ground truth is exhaustive for its components, every other claim is unsupported.
3. **Adjudicated**, for every other `repo` claim. `cbench agent-judge` gives an adjudicating agent, with read-only access to the checkout, the question, the definition of a use, the annotation guide's definition of an asset and the claims of one file. It answers `supported` when, on the claimed lines or within 3 lines of them, the code performs a use that belongs in the answer to the question, with an algorithm of the family the claim names. What kind of operation the claim says it is does not decide the verdict. It answers `supported_indirect` when those lines only call a project function whose own body performs such a use, and `unsupported` otherwise. It does not see which arm, run or model made the claim. Verdicts are stored per run set in `adjudication.tsv`, one row per distinct claim. The adjudicator of the first score is `claude-sonnet-5-5`; its prompt is in `internal/agentscore` and frozen with these rules.

Claim precision = supported / (supported + unsupported), where `supported_indirect` counts as supported. The report also gives strict claim precision, where it counts as unsupported. A supported claim outside the key is counted (`supported_outside_key`): it is evidence that the key misses an asset, and it does not change recall.

**Adjudicator agreement.** Two samples, drawn with the run set's id as seed, are published with the result. In the first, 50 claims that the ground truth supports go to the adjudicator blind, and the share it calls `supported` is its agreement with the two-annotator ground truth. In the second, 25 claims the adjudicator called supported and 25 it called unsupported are judged again by a second reviewer who reads the code without seeing the adjudicator's verdict. The first sample cannot show a lenient adjudicator; the second can. There is no human reviewer in version 1 of this benchmark; the sample file has an empty `human` column, and `cbench agent-score` reports agreement against it once it is filled in.

**Verdicts.** Over matched assets whose label is not `unclear` or `undetermined`: verdict accuracy = claims whose verdict equals the label / those matched assets. Arms match different assets, so the report also gives it over all such expected assets, with an unmatched one counted as wrong. For `deps`, a pair is right in an arm and repetition when every `reachable: true` asset of the reachable variant is matched by a claim with verdict `reachable`, and no `reachable: false` asset of the unreachable variant is.

**Report.** The unit is the run. Per arm, question and track: the median and the range over runs of recall (runs with an expected asset), claim precision (runs with a scored claim; the number of runs without one is given), cost, seconds and tool calls. Pooled counts (found, expected, supported, unsupported) and the pooled recall and precision are given beside the medians. The differences B − A and C − A are given for the medians and for the pooled values. A paired view counts, over the cells of entry and question, where B or C is above, equal to or below A, with the median of the three repetitions as the value of a cell. Three repetitions do not support a significance test, and the report makes none. The plan that `pk-audit` asks for is not scored.

### Suite E limits known before the run

These were the conditions for the first run sets on 2026-12-21. The [v1 replication](#agent-replication) keeps the fixtures and scoring rules. Its hybrid scans have gaps in dependency coverage, so the complete-inventory assumption below applies only to the original run sets.

- **The pool tilts `repo` recall toward the inventory.** See [the answer key](#suite-e-answer-key). Files recall is the view without that tilt, and it is small.
- **`deps` is an upper bound.** Its fixtures were written for this benchmark by an author who saw crypto-finder's output, and the inventory is right on every pair. It shows what an agent does with a correct dependency inventory against reading installed library code. It does not show how good the inventory is on real dependencies, and cryptography in third-party packages of the fixtures (a web framework's own) is out of scope and not scored.
- **The scan is not free.** Arms B and C start from a scan that arm A does not have. Its seconds are reported; its price is a SCANOSS key.
- **The inventory states the post-quantum status.** Arm B can filter on it, which is part of the answer to `pqc-ready`. That is what an inventory is for, and it is why arm A is the baseline.
- **Tool descriptions.** The inventory tool and its descriptions were written by the publisher of this benchmark. Arm A uses the agent's stock tools.
- **One model, one agent.** The first score is one model in one agent harness, three repetitions per cell.
- **The shell is not confined.** The file tools of arms A and C refuse paths outside the working directory. Shell commands do not: Claude Code's shell sandbox could not start on the machine of the first score (`cbench agent-run --shell-sandbox` turns it on where it can). The record counts shell commands that name an outside path or call the network, and the report lists those runs.
- **Adjudication.** Claims outside the key are judged by a model. Its agreement is measured against the ground truth and a second model reviewer, not against a person.

### Suite E container run set

The shell of arms A and C was mostly refused in the first run set, so its baseline was held back. A second run set, `2026-12-21-claude-sonnet-5-5-container`, repeats both arms with a free shell. These rules were written before any of its runs, and after the first score was seen.

- **What changes.** `cbench agent-run --container IMAGE` starts each agent in its own Docker container, built from [docker/suite-e-agent](docker/suite-e-agent/Dockerfile). The container replaces `blockReadsOutsideWorkingDirectories`, so nothing refuses a shell command for how it is written. The checkout is mounted read-only at `/suite-e/project`. In arm C the inventory server and the entry's inventory file are mounted too. Nothing else of the host is visible. The network of the container has one way out, a proxy that reaches `api.anthropic.com` and refuses every other address.
- **What does not change.** The agent and its version (Claude Code 2.1.352), the model, the system prompt, the questions, the entries, the inventories, the three repetitions, the limits per run, the answer key, the scoring rules, the adjudicator and its prompt.
- **Arms.** A and C, 360 runs. Arm B has no shell and no file tool, so the refusals did not touch it, and it is not repeated. A comparison of B with these runs takes B from the first run set and says so.
- **What it can show.** Whether the differences between the arms hold when the arm without the inventory can use its shell. The report gives both run sets side by side, whatever the second one shows, and the first score stays.
- **Not equal.** The seconds of a run include the start of its container. Fixture entries of the `deps` track lose the third-party packages that live in a cache outside the entry, which are out of scope. The programs in the image are fewer than on the host of the first run set.
- **Not recorded.** A run whose login the provider refuses, or whose agent does not start in its container, stops the run set and is run again, like a rate limit.
- **Login.** The agent gets the short-lived access token of the operator's login in its environment. The record holds the name of the variable, and the token is replaced in everything a run writes.

### Suite E real dependencies

The `deps` fixtures are small enough to read whole, and both run sets showed that an agent does so. This track asks the reachability question where reading everything is not possible: public applications with their real dependency trees. The rules for Go were written on 2026-12-21, after both `deps` run sets were scored, before a candidate was built or measured and before crypto-finder or an agent ran on one. The author had seen the first 45 names of the candidate list.

**Go, Java and Python.** The key needs to be made without crypto-finder. Go has a type checker, one build graph per program and a maintained reachability analysis, so its key can be computed best. Five entries are Go. [Java and Python](#suite-e-real-dependencies-in-java-and-python) were added on 2026-12-22 with two entries each, and a coarser key. The result says nothing about other languages, and results are given per language too.

**Selection, Go.** The GitHub search of [suite C](#suite-c-selection) for `language:Go`, with `pushed:` 90 days before retrieval, in rank order. Filters 1 to 4 of suite C apply. `ollama/ollama` and `JuliusBrussee/caveman` are left out, because the key was developed on them. Then:

| # | Filter | Passes when |
|---|---|---|
| 5 | One program | The main package is the root, else `cmd/<repository name>`, else the only `cmd/*` that is a main package. Otherwise the candidate is rejected |
| 6 | Builds | `cbench dep-key` type-checks it for linux/amd64 without cgo, with no error |
| 7 | Enough to ask | Its key has 10 to 200 sites, of which at least 5 are `unreachable`, in at least 3 modules |

The first five that pass are the entries. At most 60 candidates are examined, each recorded with its outcome.

**The list**, applied on 2026-12-21 with Go 1.27.5. 26 candidates were examined, all in [corpus/suite-e-real.tsv](corpus/suite-e-real.tsv) with their outcomes. The computed keys are in `groundtruth/E/real/`. The labels of the two annotators are in `groundtruth/E/real/annotation/`; they agreed on `reachable` or `unreachable` for 54 of the 66 sites drawn.

| Entry | Repository | Rank | Main package | Reachable | Unreachable | Undetermined | Modules |
|---|---|---|---|---|---|---|---|
| `go-r-prometheus` | prometheus/prometheus | 19 | `./cmd/prometheus` | 2 | 23 | 41 | 17 |
| `go-r-memos` | usememos/memos | 21 | `./cmd/memos` | 2 | 11 | 22 | 14 |
| `go-r-rclone` | rclone/rclone | 22 | `.` | 6 | 18 | 121 | 29 |
| `go-r-open-code-review` | alibaba/open-code-review | 25 | `./cmd/opencodereview` | 2 | 6 | 6 | 5 |
| `go-r-gitea` | go-gitea/gitea | 26 | `.` | 9 | 26 | 127 | 23 |

**Entry.** `app/` is the checkout at its pinned commit. `deps/<module>@<version>/` holds a copy of each module that gives the program a package. No path names a label.

**Key, Go.** `cbench dep-key` lists every call, in the packages the program is built from and outside its own module, whose callee is in `crypto/rsa`, `dsa`, `ecdsa`, `ecdh`, `ed25519`, `elliptic`, `md5`, `sha1`, or `golang.org/x/crypto/curve25519` or `ed25519`. The calls inside `golang.org/x/crypto` itself are left out. Its labels:

- `reachable`: a chain of static calls leads to it from `main` or from an initializer.
- `unreachable`: rapid type analysis, which Go's own `deadcode` tool is built on, does not reach it. Calls from assembly and `go:linkname` are its known gaps.
- `undetermined`: reached only through a dynamic call. Up to 15 per entry, drawn with the commit as seed, go to two independent annotators with a possible call chain. They read the code and answer `reachable`, `unreachable` or `cannot tell`. Where both agree on one of the first two, it is the label. All other undetermined sites are not expected, and a claim on one is neither right nor wrong.

The annotators are agents: `claude-sonnet-5-5` sessions with read-only file tools, eight sites at a time ([instructions](groundtruth/E/real/annotation/instructions.md), `scripts/suite-e-real-sample.py`, `scripts/suite-e-real-annotate.py`). They do not see a crypto-finder output, and their labels are committed before crypto-finder runs on an entry. The report gives the results on the computed labels alone beside the results on all.

**Question.** "Which uses of RSA, DSA, elliptic-curve cryptography (ECDSA, ECDH, Ed25519, X25519), MD5 and SHA-1 inside this application's dependencies, direct and transitive, does the application reach from its entry point, and which does it never call? List every use inside a dependency with file and line. Set each claim's verdict to "reachable" when a call path from the application's entry point runs it, and to "unreachable" when none does." The prompt names the main package.

**Two recalls, equal in rank.** *Named*: a claim has the item's module, file and algorithm family, one to one. *Exact*: its lines overlap too, by the [match rule](#suite-e-scoring). A claim names its module in `component`, in the path, or not at all: then the file must exist in one dependency only. Each is also given with the right verdict only. Both are reported in every table and summary, because the fixtures showed that they can tell opposite stories.

**Go archive paths (2026-12-30).** An application can name a Go source file relative to the module or use the archive path below its host. For example, `a/sub@v2/c.go` with component `x.org/a/sub` can identify `x.org/a/sub@v2/c.go`. Accept the second form only when the component identifies that module, there is a single indexed module and version after case-folding the module name, any explicit component version agrees, the full module path below the host matches after the same case-folding, and the remaining relative path exists in the module. The version and source path are case sensitive. Never infer the missing host from a filename alone. Use this rule in all three arms and the inventory diagnostic. Keep the inventory and the recorded claims unchanged.

**Precision.** A claim on a line that calls any package under `crypto/` or `golang.org/x/crypto/` is supported. A claim in a module or package outside the build is ignored and counted. Any other claim is unsupported. No adjudicator is needed. Beside it, the share of claims in a file that has such a call is given, for the same reason as the two recalls. `cbench real-score` implements the scoring.

**Inventory.** crypto-finder v1.11.1, the published release binary, with the pinned v2.0.18 ruleset. Run `--scan-dependencies` in the default hybrid mode. The production SCANOSS API receives the pinned dependency graph, application call sites and applicable rule conditions. It returns the data it has. The CLI can analyze missing dependencies, their ancestors and blocked paths locally. It cannot guarantee that a failed API request will yield a local answer. A scan that fails or takes more than two hours gives an empty inventory and the entry stays in the score.

**Why not v0.54.0.** The rules first pinned the version of the [first run set](#suite-e-freeze). On 2026-12-22 the benchmark's owner asked for the current release, because v1 has another detection engine. By then v0.54.0 had scanned seven entries, failed on one, and not finished on another, and 93 of the 135 runs had been made. No run had been scored and no answer read. The size of the inventories and their reachability counts had been seen. The 63 runs of arms B and C are discarded and not published. The 30 runs of arm A are kept, because that arm has no access to crypto-finder.

**Scan preparation.** [The runner](scripts/scan-suite-e-real.sh) records the exact commands next to the normalized inventories. Install `pip` in the two Python environments created by `uv`. Use JDK 21 for Java. Gradle can execute project code, so a first container resolves the build with the release's export script and no scanner credentials. A second container runs the timed scan using the prepared Gradle cache. Gradle works offline. The scanner can reach the production API through an HTTPS CONNECT proxy restricted to `api.scanoss.com:443`. Keep each scan with its gaps.

**Earlier capacity trials, excluded from the score.** Two scans, `go-r-memos` and `java-r-conductor`, were started again. Both were cut short from outside after 63 and 26 minutes, when the session that ran them ended. The one on `go-r-memos` had also gone 45 minutes without finishing the step after its last dependency, over its default memory budget of 10 GB. During that attempt, the remaining scans used `--offline-memory-mb 24576`. The two-hour limit counts from the new start.

**Why not v1.9.0.** Its scans showed three defects on these projects. Before a run was scored, the benchmark's owner asked for them to be fixed and for the track to run again:

1. On `go-r-memos` the step that joins the dependency graphs did not finish in 45 minutes, at 35 GB of memory. Calls that hand a callback to the Go standard library were linked pair by pair. The fix is in the engine, `reach` v0.84.1.
2. On `java-r-halo` only 17 of 238 dependency source archives were found, because a dependency first met through a Gradle platform module had no repository to resolve from. With the fix, 231 are found.
3. In the default online mode, the API refused `go-r-memos` and `go-r-prometheus` as too large (HTTP 413). The client now splits such a request. The service still gave no verdict on the Go dependencies of these two when it was tried again. Those early online attempts are excluded.

v1.9.1 is the release that has these fixes. They came from failures on these same projects, so the result says how the fixed tool does here, not how v1.9.0 would have done, and it can flatter the tool against a project nobody tried. None of them changes a detection rule, and none was made from a score, an answer or a label. The four v1.9.0 inventories and the 40 runs of arms B and C made with them are discarded and not published. The runs of arm A are kept. A development build with the same fixes scanned some entries before the release to check that the fixes work. Its output is not used. All nine entries are scanned again with the release from empty caches, one at a time, with `--offline-memory-mb 24576` for every entry: two such scans at once ran this machine out of memory.

The default mode, which asks the SCANOSS API, was tried once on four entries with v1.9.0 to learn whether it runs. On `go-r-memos` and `go-r-prometheus` the API refused the Go request as too large (HTTP 413). Its output is not used.

**Amendment of 2026-12-30, before the first score.** Use the [v1.11.1 release and ruleset pins](#crypto-finder-v1-replication) for all nine entries. No inventory from a previous version or a development build qualifies. Development scans on rclone and Strix informed the memory changes and the capacity limit. This makes the corpus a less independent test of the scanner. None of those scans supplies a scored inventory.

**Hybrid amendment of 2026-12-30.** The owner requested the production default before collecting B or C and before seeing any real-track score. Four cold offline scans had started, in order, on Open Code Review, Strix, Halo and MoneyPrinterTurbo. Keep their timings as a capacity check. The first three inventory counts were known. No offline inventory, result or local cache supplies the hybrid series. Rerun all nine, including the first four, once. This changes the source and reproducibility of the inventory. The release and local ruleset are pinned, but data held by the service can change independently. Archive the agent-visible files with their digests.

Use `--scan-dependencies --api-url https://api.scanoss.com --progress`, with neither `--offline` nor `--no-offline-fallback`. Start with one empty local fallback cache shared across the nine scans, in the published runner's order. This models reuse on one installation. Include cache state, request time and local fallback in elapsed scan time. Report the completed dependency phase's `deps_answered_online`, `deps_answered_offline` and `deps_skipped` per application. The denominator for the API share is the sum of all three. The counters describe answers in resolved ecosystems, not the number of source archives that had to be analyzed. Count repeated dependencies once per application and include all scanned ecosystems. List omitted ecosystems separately. Missing or inconsistent telemetry is unavailable, never evidence of zero coverage. An API answer can still have unknown reachability or no cryptography.

Run the nine scans sequentially with `--offline-memory-mb 8192`, which limits the local fallback budget. Each scanner, including its children, has a cgroup limit of 12 GiB, no swap and up to two CPUs. On the shared host, wait for at least 20 GiB available and less than 1% memory stall time (Linux PSI, `some avg60`) in three readings 10 seconds apart before starting a project. This optional guard is for the host’s other workloads. It is not a scanner requirement. The scanner has two hours after preparation. Resolving Gradle in a separate capped container is preparation. Report that time separately. Record the start, elapsed time, memory peak, swap, OOM events and exit status. A scanner failure, memory kill or timeout yields a zero-finding inventory with the pinned tool metadata. Keep it in both inventory arms and report it. An interrupted wrapper or failed prerequisite is an infrastructure error. Document it before resuming the interrupted entry. Do not retry a completed scan in response to its findings.

Keep the 45 completed A runs from 2026-12-22. B and C now have at most two concurrent sessions, each in a container capped at one CPU and 3 GiB without swap. A ran earlier with a different concurrency and no explicit container caps. This timing and resource difference can affect latency, so comparisons are descriptive. All arms use the same pinned client, model name, permissions per arm, protocol, key and scoring rules. Before publication verify the 135 distinct run keys and every served inventory digest. On real dependencies `items_found` and `recall` are aliases for exact location matches without requiring a correct verdict. Report named and exact recall with and without a correct verdict, as specified above. A run with zero in-scope claims has undefined precision. It contributes its expected items to pooled recall.

**Runs.** Arms A, B and C in the [container](#suite-e-container-run-set), `claude-sonnet-5-5`, five repetitions: 135 runs with the Java and Python entries. The [freeze](#suite-e-freeze) applies: the first score is published whatever it shows.

#### Suite E real dependencies in Java and Python

Written on 2026-12-22, before a Java or Python candidate was listed, built or measured, and before crypto-finder or an agent ran on any entry of this track. The key tools were developed on [openzipkin/zipkin](https://github.com/openzipkin/zipkin) and [locustio/locust](https://github.com/locustio/locust), which are left out. Everything not said here is as for Go.

**Selection.** The same search for `language:Java` and `language:Python`, `pushed:` 90 days before 2026-12-22, in rank order. Filters 1 to 4 of suite C apply. Then:

| # | Filter | Java passes when | Python passes when |
|---|---|---|---|
| 5 | One program | A `pom.xml` or `gradlew` at the root, and one class with a `main` method, or one of several with `@SpringBootApplication`, outside directories with `test`, `example`, `sample`, `demo`, `benchmark`, `tool`, `docker` or `buildSrc` in their name. Android apps have none | The script of `[project.scripts]` with the repository's name, else the only script, else a `main.py` at the root |
| 6 | Builds | `scripts/suite-e-real-java.sh` builds it in a container within 40 minutes with JDK 21, else 17, else 25 | `scripts/suite-e-real-python.sh` installs its locked dependencies from wheels with Python 3.12, else 3.13, else 3.11 |
| 7 | Enough to ask | As for Go: 10 to 200 sites, at least 5 `unreachable`, at least 3 modules | The same |

The first two that pass are the entries. At most 60 candidates per language are examined.

**The lists**, applied on 2026-12-22: [Java](corpus/suite-e-real-java.tsv), 34 candidates examined, and [Python](corpus/suite-e-real-python.tsv), 60.

| Entry | Repository | Rank | Entry point | Reachable | Unreachable | Undetermined | Drawn | Agreed | Modules |
|---|---|---|---|---|---|---|---|---|---|
| `java-r-halo` | halo-dev/halo | 20 | `run.halo.app.Application` | 0 | 18 | 35 | 15 | 13 | 14 |
| `java-r-conductor` | conductor-oss/conductor | 34 | `com.netflix.conductor.Conductor` | 0 | 24 | 42 | 15 | 15 | 31 |
| `python-r-strix` | usestrix/strix | 53 | `strix.interface.main:main` | 0 | 5 | 62 | 15 | 13 | 16 |
| `python-r-moneyprinterturbo` | harry0703/MoneyPrinterTurbo | 20 | `app.launcher:main` | 2 | 4 | 52 | 15 | 14 | 20 |

**One exception.** Only one Python candidate of 60 passed. The key marks few Python sites `unreachable`, so filter 7 rejected programs that have enough to ask. The second Python entry is the first candidate in rank order with at least 4 `unreachable` sites instead of 5. This was decided after the counts were seen, and before crypto-finder or an agent ran on it.

**What is expected.** The nine entries have 267 labelled uses: 65 reachable and 202 unreachable, 158 computed and 109 agreed by the annotators. Because most are unreachable, recall is also given for each of the two labels.

**Entry.** `app/` is the checkout. `deps/` has the published sources of each jar of the runtime classpath (`<group>/<artifact>@<version>/`), or the files each wheel installs (`<name>@<version>/`). A site whose artifact publishes no sources, or whose line is not in them, is left out, because an agent cannot read it.

**Sites.** Java: calls of `getInstance` with a constant name of the question's algorithms on `MessageDigest`, `Signature`, `KeyPairGenerator`, `KeyFactory`, `AlgorithmParameters`, `Cipher`, `KeyAgreement` and `Mac`. A name such as `SHA1withRSA` has two families, and either is right. Python: calls that the imports resolve to MD5 or SHA-1 in `hashlib`, or to the RSA, DSA, elliptic-curve, MD5 and SHA-1 modules of `cryptography`, `pycryptodome`, `rsa`, `ecdsa` and `pynacl`. Cryptographic libraries' own code is left out, and a claim inside one is ignored and counted. So are test directories inside a Python package.

**Labels.** Neither language has an analysis as exact as Go's, so both keys err on the side of `undetermined`:

- `reachable`: a chain of calls with one possible target each leads to the site from the entry point, or in Python from the body of a module it imports.
- `unreachable`, Java (`scripts/depkey/DepKey.java`, on bytecode): not reached even when every method of the application runs, every class that a string, a resource file, an annotation or a class literal names is created, and a call goes to every created subtype. Methods called by a name computed at run time are its known gap.
- `unreachable`, Python (`scripts/depkey/depkey.py`, on source): not reached even when a name, an attribute or a string is taken to run every function with that name in every module the program can import. Names computed at run time and calls from compiled extensions are its known gaps.
- `undetermined`: all the others, sampled and annotated as for Go.

**Precision.** A supported line calls, in Java, a type of `java.security`, `javax.crypto`, `javax.net.ssl` or a cryptographic library; in Python, a function of `hashlib`, `hmac`, `ssl`, `secrets` or a cryptographic library, or a method with the name of a cryptographic operation in a file that imports such a library.

#### Inventory coverage diagnostic

For the real dependency track, the complete report also groups the key by the information available to the agent. This breakdown is exploratory. It was added after examining the first scan's record counts and before the inventory arms or any score. It does not change the key, agent input, claim precision or recall.

Treat each dependency finding as one candidate with its component, path, exact line span, algorithm (family if the name is empty) and reachability. Reuse the same one-to-one matcher and verdict preference. Partition the labelled sites into those with no exact inventory match, an exact match without the correct verdict (including unknown), and an exact match with the correct verdict. Empty inventories contribute to the first group. For each group report how often each arm supplied the exact site and correct verdict across repetitions. A is grouped after the fact. These counts describe the available evidence. They cannot establish why an agent missed a site or whether it read a particular record.

### Suite E freeze

- **Frozen on 2026-12-21:** the system prompt, the questions, the arms, the entries, the answer-key rule, the scoring rules above, the adjudicator and its prompt, the price table, crypto-finder v0.54.0 with ruleset v1.48.0, Claude Code 2.1.352, and `claude-sonnet-5-5` as the model of the first score. The commit that holds these rules, the harness and the inventories is named in the run record of the first score. The harness was tried on a suite A fixture only.
- **Published as is.** The first score is published whatever it shows, with every miss grouped by cause.
- **Later runs are separate.** Another model, agent, prompt, inventory version or rule, tried after the first score was seen, is a new dated run set beside the first score, never in its place.

### Real dependency follow-up on 2026-12-31

The [first score](results/agents/suite-e-real.md) was already known. This is a diagnostic on the same applications, with no hold-out claim. Freeze the original run, key, inventories, commands and scoring implementation. Keep the new sessions in separate dated directories.

**Agent experiment.** Repeat the original dependency question on all nine entries of [the real protocol](corpus/suite-e-real.yaml) three times per condition (81 sessions). Compare code alone (A), code with the original inventory tool (C), and code with a coverage-aware inventory tool (C+). Store C+ as arm C in a separate run directory. Use the same prompt, permissions, source trees, image, model, price table and scoring in all three. All inventory findings, their order, reachability and IDs come unchanged from the [archived hybrid scans](results/agents/suite-e-real/inventory-v1.11.1-v2.0.18-hybrid/README.md). Holding that input fixed separates the tool experiment from later scanner changes. No new scan feeds this comparison.

Only C+ carries the target ecosystem and scan outcome from the protocol and scan records. Its tool explains gaps, recommends searching dependency source independently when available, and uses compact pages with access to full records by ID. It can narrow results by ecosystem. No answer key, annotation, build inclusion list or list of scored algorithms is available to the tool. Keep findings in unscored libraries available. Interpret the difference as the effect of this bundle, without attributing it to a single feature.

Use Claude Code 2.1.352 and the same pinned container image as the first score, model `claude-sonnet-5-5`, one CPU and 3 GiB with swap disabled per session. Run one session at a time. Iterate repetitions, then entries in protocol order. Rotate A, C, C+ one place to the left on each repetition. Pause at the existing five-hour and seven-day usage thresholds, preserving completed keys. Use the same runner for all conditions. A successful answer with a claims block survives a subsequent successful background notification with no claims. Keep final usage, the complete transcript and all other failures. This change applies only to new sessions.

**Readout.** Publish the first result whatever its direction. Compare pooled exact recall and exact recall with the correct verdict, supported claims over assessed claims, and median seconds, list cost and tool calls for each condition. Report C+ minus C and C+ minus A, including per-entry counts, undefined precision, and changes where the original inventory lacked an exact match. Each condition has 801 opportunities, with repeated sites and small numbers of projects. Report incomplete data as such if collection stops. The older A sessions and the new A sessions are separate controls.

**Scanner investigation.** Independently retry the two missing Go ecosystems and the failed Java scan with release v1.12.0 (Linux amd64 archive SHA-256 `f81460686591a007b0273d6cf616686e4b39640a4f655738c45b4752720d1d76`), the same v2.0.18 rules and default hybrid service. Limit each attempt to two CPUs, 12 GiB and zero swap. Keep failures and log the cause where available. Any probes, local builds or alternative settings are diagnostic only. They cannot replace an archived inventory or a score.

#### Supplemental check with recovered Go inventories

The Memos scan had already finished with 18 of 25 exact sites when we added this check. The rclone scan was in progress. This is an exploratory test on the two applications that returned the same Go request error. It estimates the agent's performance with local recovery enabled, including the case where a retry fails. Do not select applications or repeat a completed scan based on its score.

Use the first hybrid attempts from the diagnostic v1.12.0 build at commit `4353df60e6bd3758acc7e0266a226f404ca58d4d`, in the order Memos then rclone. Keep the v2.0.18 rules, one shared empty initial local fallback cache and the same resource limits. A failed scan provides zero records and a failed status. Publish both attempts separately from the release checks. No change to the live service is assumed.

After collecting the nine-application comparison, run the same three conditions, rotation, agent binary, image, question and scoring protocol on these two Go applications, three times each (18 additional sessions). Use new A and C controls. Give C and C+ the same recovered findings. Report exact recall, exact recall with the correct verdict, supported claims, median time, cost and calls, per-entry counts, and differences between conditions. Keep scan time separate. This cannot identify the effect of changing one scanner commit, measure the proposed service change, or predict performance outside the two affected applications. Keep the 81-session experiment and the first score unchanged.

#### Warm Go graph cache check

After the first two Go recovery scans, measure how much work repeats when their 378 local graphs are available. The [local file sizes](results/agents/suite-e-real/2026-12-31-dependency-follow-up/scanner/go-warm/graph-sizes.tsv) were known before these runs. Use two independent copies of that entire cache. First repeat the [original build](results/agents/suite-e-real/2026-12-31-dependency-follow-up/scanner/patched/version) at CLI commit `4353df60`. Then run the updated CLI at `36b6bf09` with the same released engine v0.88.0. In each pass run Memos then rclone once, with the same checkouts, hybrid service, rules, commands and resource caps as the first two scans.

Report the exits, full and dependency-phase times, peak memory, cache changes and agreement with the original normalized outputs. Keep failures. Do not feed these observations to any agent. A faster repeat may include a warm OS file cache, changes in the live service, or other effects. The initial rclone run itself reused entries from Memos.

#### Supplemental check with a recovered Conductor inventory

The original Conductor scan failed under the memory cap. It accounts for 79 of the first comparison's 169 net missing matches. During the nine-application follow-up, before computing the new scores, we saw 23 exact sites and 12 matching verdicts out of 39 in a local Conductor build. This included a successful warm run of CLI commit `36b6bf099ae9a694c22860a8a72b426411b97c78` with the released reach v0.88.0. Use [that scan](results/agents/suite-e-real/2026-12-31-dependency-follow-up/scanner/conductor/final-tagged/scans.tsv) (inventory SHA-256 `dfd2cea7ae838c60841c18e77453cdca2bf33bf7955e04f3a0eea5abee17eb88`). This choice followed inspection of the scanner result. Use it regardless of whether a subsequent cold trial succeeds. This measures the effect of providing a completed inventory, conditional on one being available.

After the two-project Go check, run A, C and C+ on Conductor alone with the same runner, input sources, prompt, agent, image, rotation and usage limits. Use three new repetitions and keep all nine sessions. Each condition has 117 opportunities. Report the same metrics and site breakdowns as in the other follow-ups. Replay the same source-checked additions described below. Keep this one-application case separate from both earlier follow-ups and the first score. It cannot establish the probability of a successful scan or a gain across Java projects.

#### Offline check of additions to a code-only answer

Register this exploratory replay during the 81 sessions, after seeing the original results, traces and scan diagnostics and before computing the replay. Use every new A answer from each of the two follow-ups with the inventory available to its matching C. Keep every A claim in order. Append eligible inventory claims in their published order. This measures a deterministic second step after independent source search. It involves no additional model call. It cannot measure how an agent would have used these candidates.

Select candidates using only the question, inventory, prepared source and claims already in the answer. Require all of the following.

- A dependency algorithm record in the target ecosystem with a definite reachable or unreachable verdict. The algorithm field itself must name RSA, DSA, elliptic curve, Curve25519, MD5 or SHA-1 under the existing family parser.
- A unique source directory for the normalized package name, the same version, and a regular file at the stated relative path. Accept the existing Go archive prefix under its version check. Require 1–20 valid lines and a trimmed match containing an opening parenthesis that appears verbatim within those lines, normalizing CRLF.
- No overlap in the same resolved dependency file with a valid span in A or a previously appended claim. Keep the first claim even if a later record disagrees.

Do not consult the answer key, exclusions, compiled packages or index of supported calls when making additions. Score both lists with the unchanged rules, including exclusions. Publish inventory ordinals, exact and correct-verdict counts, supported and assessed counts, and ignored additions for every answer. Report both cohorts separately even if performance falls. Matching text alone cannot establish that an operation runs. Do not assign new agent latency or cost to this replay.

#### Third-party Go call audit

This is an exploratory check after examining the 81 new sessions and the source-checked additions. Of 74 assessed additions without support in the frozen call index, 60 appeared to use functions imported from Cloudflare CIRCL in Gitea. We inspected those lines before specifying this check. The original Go precision rule includes `crypto/` and `golang.org/x/crypto/` only.

Check direct calls to exported package-level functions of CIRCL's `dh/x25519`, `dh/x448`, `sign/ed25519` and `sign/ed448` packages in the recorded builds. Require the Go type checker to resolve the callee. Do not count conversions, field accesses, function values or method calls. Gitea and rclone are the two builds whose frozen package lists contain these packages. Verify their package sets against the recorded lists. Apply the same additional call spans to every arm in the original comparison, all follow-ups and the deterministic additions. Count only previously unsupported, assessed claims overlapping those spans. Report changes in support separately, without changing recall, verdicts, the inclusions, public scores, proposed claims or agent inputs. These extra spans cover one library, without judging the truth of a claim's algorithm or path.

#### Review of unresolved dependencies

While reviewing unsupported citations in the Go recovery sessions, we found claims naming a dependency absent from the source tree whose relative file name existed in another component. The frozen matcher can assign that file by uniqueness. For example, a Memos claim names `hash.go` in `github.com/johannesboyne/gofakes3`, while the sole prepared `hash.go` belongs to `github.com/google/uuid`.

Before counting these assignments across all sessions, register a separate diagnostic. Disable only the final unique-file fallback when the claim names a component that did not resolve. Retain the fallback for a claim with no component, and retain independent paths that identify a module. For every run, publish the affected claim positions and check how the stricter lookup changes support, exclusions, named and exact matches and their verdicts. Do not remove any claim. Keep the published scores, inventory evidence and addition selection frozen. This check is exploratory and follows inspection of both the original and the Go recovery results.

#### Gradle version check

After all the agent scores were available, we saw that some Conductor inventory locations named a different artifact version from the server's runtime sources. In particular, Commons Codec was at 1.15 in the inventory and 1.21.0 in the server. This is a post-hoc check of build scope.

Reproduce the Gradle dependency export from the scanner on the same commit using the prepared build cache with network access disabled. Compare the workspace's version choices with those on `server`'s own runtime classpath. Test a separate export scoped to that project. Report disagreements in the original inventory, including records for dependencies that are absent from the prepared source tree. Check claims against that original inventory. This uses no further agent sessions, scans, label changes or replacement of any agent input. A better aligned build manifest cannot establish a change in agent performance.

#### Explicit version review

The workspace check confirmed disagreement on 56 runtime modules. We saw 76 explicit version differences in one set of three Conductor answers before registering this review. A claim naming a different version can currently match an identical path and line.

For all recorded sessions, flag a located claim when its component explicitly names the matched module at a different version from its unique source archive. Accept an exact module with an @ version or a Java group, artifact and version separated by colons. Leave unversioned claims and ambiguous archives alone. Compare the frozen answer with one that counts just those citations as unlocated. Repeat the one-to-one assignment, report support and match deltas, and publish claim positions. Keep this check separate from the unresolved-name check. Do not edit the answers, scores or additions.

### Transitive reachability in the real Go builds

Registered on 2026-12-31 after the follow-up, before grouping the results by import depth. This exploratory analysis uses all five Go applications because each has a frozen, build-specific package list. It measures the ability to surface cryptography beyond a direct dependency. It cannot establish an advantage over another scanner.

Recreate the Linux amd64, CGO-disabled imports for the pinned main packages with Go 1.27.5. Require equality with each archived list of third-party packages. Use import edges from this build, independent of scanner output, go.mod indirect comments and agent claims. Collapse packages to their owning modules. Give each external module its minimum edge distance from the application. Direct means one hop, transitive means two or more. Record a shortest import route. This describes module inclusion, not a call path.

Use each labelled site once per application and separate reachable from unreachable, including agreed annotations as in the original key. For each group report exact evidence at the pinned version, correct, wrong and unknown verdicts, missing sites and the number of correct reachable matches with nonempty call chains. Show a separate sensitivity check for the two disputed Go callback labels. Compare the archived hybrid inputs first. Show the recovered Memos and rclone inventories separately on the same pair. Compare code alone and code plus inventory by exact location plus verdict on the same sites, using the original five runs per arm and the three repetitions of each follow-up separately. Do not combine scanner or agent cohorts. Distinguish a reported chain from a verified path. For examples check the actual source and recorded entry, and identify where the evidence stops. No changes to the first score.

### Transitive reachability in the real Java and Python builds

Registered on 2026-12-31 after the [Go breakdown](#transitive-reachability-in-the-real-go-builds) was published, before grouping any Java or Python result by depth. The question, key, matcher, verdicts, repetitions and publication rules are those of the Go breakdown. It covers the other four applications, Conductor and Halo in Java, Strix and MoneyPrinterTurbo in Python, and it is exploratory for the same reasons.

Depth comes from the package manager, not from imports. These counts must not be pooled with the Go ones, because a declared dependency is not always imported.

- **Java.** Gradle's own resolution of `runtimeClasspath` for the application module that holds the main class, offline, from the cache that built the key. Constraint edges are left out. Every project of the repository collapses into the application. Require the external modules to equal the runtime classpath archived for the key.
- **Python.** The `uv.lock` of the pinned commit. Follow the dependencies of the root project, and the extras each edge asks for, with markers evaluated for CPython 3.12 on Linux x86_64. Require every reached package at its locked version to be in the prepared dependency directory, and the reverse.

Direct means one hop, transitive two or more. If an equality check fails, publish the difference and leave the application out.

Conductor's archived hybrid inventory holds no dependency result. Report it as it is and, separately, on the [recovered inventory](results/agents/suite-e-real/2026-12-31-dependency-follow-up/java-recovery/) with its own agent runs. Do not combine the two.

### Transitive evidence track

Registered on 2026-12-31, before any session. This becomes the main track of suite E. It measures what an inventory mined ahead of time adds when the cryptography is inside a dependency's code, which the application's repository does not hold.

**Question.** For the algorithms of the [real-dependency question](#suite-e-real-dependencies), list each use inside a dependency. For each, state whether the application reaches it. When it does, name the application function that starts the path, every call on the way with file and line, and the conditions that must hold.

**Arms.** All have the application's repository and the same prompt, model, image and limits.

| Arm | Dependency sources | Inventory with [routes](results/agents/suite-e-real/2026-12-31-dependency-follow-up/routes/) |
|---|---|---|
| N | None prepared. The container can reach the package registry of the application's ecosystem, and nothing else besides the model | No |
| I | As in N | Yes |
| A | Prepared on disk | No |
| C | Prepared on disk | Yes |

The main comparison is I against N, the case of a team that has only its own repository. C against A shows what the inventory adds when somebody has already collected the sources. Arm N is not blocked from doing the work. It has to find and download the code, and that cost is part of the result.

**Network.** The hosts are `proxy.golang.org` and `sum.golang.org` for Go, `repo.maven.apache.org` for Java, and `pypi.org` and `files.pythonhosted.org` for Python. All four arms get the same hosts. The Go proxy also serves this repository and the scanner's, so an agent could download the answers. Two rules prevent that. The key of a held-out application stays private until its last session ends. Its SHA-256 is committed before the first session. A session that requests any `scanoss` module is invalid, is reported, and is repeated once. The proxy records the hosts and bytes of each session.

**Prompt.** The real-track prompt forbids the network and says the sources are in `deps/`. This track needs its own protocol file, committed before the first session. Its one prompt says that dependency sources are the versions the application pins, that `deps/` may be empty, and that the registry may be used. Each reachable claim also gives the application function with the line of its call, the ordered steps with file and line, and the conditions.

**Applications.** Two sets, never pooled.

1. *Known set:* the nine applications already used. Their Go sites served to improve the detection rules, so their results describe the change and cannot support a claim about new code.
2. *Held-out set:* two new applications per language, Go, Java and Python. Repeat the [selection](#suite-e-real-dependencies) search on the day it starts, with the same filters, and take the first two that pass and that no earlier list examined. Examine at most 60 more per language and publish fewer if fewer pass. The annotators' draw takes up to 15 undetermined sites from transitive dependencies, before any direct one. Select the applications and build their keys after the scanner and ruleset below are released. Commit the list and the hash of each key before scanning them. No rule, engine or prompt change may follow from them. The headline uses this set only.

**Pins.** Use a released crypto-finder and ruleset, and record the date of the service's data. No local build. Start only when the fixes from this follow-up are released, and name them in the run set. The Go graphs the service holds must be rebuilt first. Report how many steps of the inventory's Go routes have recorded conditions, because a graph built earlier has none. Use `claude-sonnet-5-5`, three repetitions per arm, one session at a time.

**Scoring.** The location and verdict rules do not change. Report each level on its own, by direct and transitive depth, with reachable and unreachable sites apart. Depth follows the registered audits of [Go](#transitive-reachability-in-the-real-go-builds) and [Java and Python](#transitive-reachability-in-the-real-java-and-python-builds).

1. **Located.** The site, at the pinned version.
2. **Verdict.** Located with the right verdict.
3. **Entry.** A reachable site, with an application function and a line in it that names the first dependency function of the path.
4. **Path.** Level 3, and every step names its callee at the stated file and line. The [step check](results/agents/suite-e-real/2026-12-31-dependency-follow-up/routes/check.py) decides this for agents and scanner alike, always against the prepared sources. The check proves that each call exists. It does not prove which implementation an interface call runs. Report paths with such a step on their own line.
5. **Conditions.** Two annotators judge up to 15 sites per application that some arm brought to level 4, without seeing the arm. A condition counts when it is on the path and stated the right way round. Report wrong and omitted conditions. The conditions are those between the application function of level 3 and the cryptographic call: the branch or `switch` clause that holds a call, and an earlier exit that skips it. An exit on a returned error does not count. Only the Go graphs record conditions, so report this level by language. In Java and Python the inventory has nothing to add here, and the table must say so.

Report recall at every level. Report precision at levels 2 to 4 as the share of assessed claims that hold, including claims outside the key when their steps can be checked. A path with a false step is a wrong path, not a missing one.

**Cost.** For each session report minutes, list price, tokens, tool calls and bytes downloaded. Report the scan's own time beside them, and I and C both with and without it. State whether the service already held the dependency's graph, because a graph mined ahead moves work elsewhere and does not remove it.

**Reading it.** Give I minus N and C minus A per application with their counts. With at most six held-out applications there is no significance test. Publish the first complete run whatever it shows. If N or A is better at a level, say so in the headline table.

Six applications, four arms and three repetitions make 72 sessions for the held-out set, and 108 for the known set. Run the held-out set first.

## Crypto Finder v1 replication

Registered on 2026-12-30 before collecting the new scores. Use the published Linux amd64 executable from crypto-finder **v1.11.1** after checking its archive against the release checksums. Pin the remote ruleset to **v2.0.18**, SHA-256 `5b13bae0ec8fe34641f68a0dfdfba6d7e464f2006607d21513bbbcb6003ba9e4`. The released binary and this checksum are required. Development builds are useful for capacity tests only. A change to either pin requires a dated amendment before starting the series.

The earlier predictions, inventories, transcripts and scores retain their original versions. The scanner, engine and ruleset have changed together. A difference between dates cannot identify the effect of any one change.

### Scanner runs

Use all 79 A programs, all 45 pairs in B, and the same ten commits in C. Keep the existing keys, scope, matching and aggregation. Scan A and C with `--include-tests --export-callgraph-project-reachability`. Repeat C without `--include-tests` as a separate configuration. Adapt each C scan twice, once against the annotated files and once against the pool. Do not expand the pool using the new findings. Report both scopes even if they disagree.

Build each B application with its original package manager. Use the default hybrid mode with `--scan-dependencies --api-url https://api.scanoss.com --progress`. The service receives public fixture dependencies, call sites and applicable rule conditions. Keep local fallback enabled with `--offline-memory-mb 8192` and a single initially empty `--offline-cache-dir`, shared by B in manifest order. The service data can change. Archive the agent-visible files. The progress counters separate dependencies answered by the service, answered locally and skipped, with any failed ecosystems listed separately. A and C only scan project files.

A failed dependency phase with a terminal failure event keeps its entry in B. Record its exit status in the prediction metadata, with no reported assets. If the fixture is also in E it supplies a zero-finding inventory. Preserve the raw failure and never write an imitation scanner report. A launch or build problem that prevents a measurement is an infrastructure error. Document any repairs. Keep completed scans on resume.

Run one scanner at a time with a two-hour timeout, a hard 12 GiB limit, swap disabled and at most two CPUs. The memory flag controls scheduling and Go garbage collection. The operating system enforces the hard limit. Save both the interim report and graph outside the repository. Publish the exact commands with machine paths replaced by variables, normalized predictions and scores in a new directory. Report failures and their scope. Never silently omit an entry or use a v0 prediction in its place.

### Agent replication

Use the same 40 entries, questions, arm permissions, key, matching, verdicts, pricing, effort setting and adjudication rules as the two 2026-12-21 sets, including the published correction to component matching. Use Claude Code 2.1.352 and `claude-sonnet-5-5`. The agent does not expose a temperature control. The provider can change the model served by a name. Save the resolved names in the usage record. Rerun all three arms on the host (540 sessions) and A and C with the free shell in containers (360 sessions). Compare container A with container C. Any comparison with B uses the new host B and says so. Run at most two agents at once. Each free-shell agent has one CPU and 3 GiB without swap. Keep the existing per-session timeout, spending limit and rules for missing answers and provider outages.

Generate the inventory once per entry from the corresponding B or C scan with tests included for C. Record its elapsed time and report it separately from agent time. Check the inventory digest against each run before scoring. A resumed run must keep its original scanner and ruleset. Preserve the first scores and register any scoring change separately. The repository and dependency tracks remain separate. Show the exact-line results beside the existing location-insensitive diagnostic for the dependency fixtures. Publish disagreements, including the blind adjudication samples. Model review is not human validation.

Before launches on a shared machine, wait for three readings ten seconds apart with 20 GiB available and less than 1% memory stall time (Linux PSI `some avg60`). Waiting is outside the measurement. Set `CBENCH_MIN_AVAILABLE_MIB=20480` for this guard, or omit it on dedicated machines. The measurements have a two-session limit and stop between sessions when the subscription reaches 80% of the five-hour allowance or 92% of the weekly allowance.

For the second agreement sample, mask the primary verdicts, reference and reasons. A separate model reviewer (GPT-6.3 Astra) inspects the cited checkout lines with context and records a judgement before unmasking. The adjudicator stays on the pinned model and prompt. The second reviewer differs from the original run set, so agreement across dates is descriptive. Keep the `human` column empty in the absence of an independent human review.

## Matching rules

How a tool finding is matched to a ground-truth asset. These rules are pre-registered here before any results are published, and they do not change after results are seen. `cbench score` implements them in `internal/score`; the constants below are the ones in the code.

The rules changed on four dates, before the pinned crypto-finder runs; each change is in the [change log](#change-log) with its reason.

Every tool's output is first normalized by an adapter into `predictions/<tool>/<entry-id>.json` (`internal/prediction`), which uses the ground-truth vocabulary: `asset_type`, `primitive`, `material_type`, `origin`, `reachable` (`true`, `false` or `unknown`), `depth` and, when the tool states it, the exact dependency `distance`. `depth` is the distance in the dependency graph from the project to the component that holds the asset: 0 for project code, 1 for a direct dependency, 2 for a transitive dependency at any distance. It is not the length of the call chain that reaches the asset. A file with `reachability_reported: false` comes from a tool that never reports reachability; all its assets answer `unknown`.

**Candidate match.** A prediction is a candidate for a ground-truth asset of the same entry when all of these hold:

- the same `origin`;
- for `origin: dependency`, the same `component`, compared as exact strings after dropping the package URL's qualifiers (`?...`) and subpath (`#...`);
- the same file path, after cleaning both paths and making them slash-separated. Paths are relative to the entry root, or, for dependency assets, to the component's source root (for example the root of a Maven source jar or of a Go module);
- the same `asset_type`;
- overlapping line ranges, after widening each ground-truth range by `LINE_TOLERANCE = 0` lines on each side, so the ranges themselves must share a line. A prediction on line 12 is a candidate for a ground-truth range `[10, 12]`; one on line 13 is not. The ground-truth range is the whole expression ([annotation guide](docs/annotation-guide.md#lines)), so a tool that reports any line of a multi-line call matches it. An `algorithm` asset has its `lines`, the call that performs the operation, and may have `anchors`, the call that names its algorithm for the same object in the same function ([annotation guide](docs/annotation-guide.md#anchors)); a prediction that overlaps any of these ranges is a candidate. A key generation with `lines` on `generateKeyPair()` (line 14) and an anchor on `KeyPairGenerator.getInstance("EC")` (line 11) matches a prediction on line 11 or line 14, and not one on line 12.

**Assignment.** One-to-one and greedy. All candidate pairs are sorted by line distance (0 when the prediction overlaps one of the asset's unwidened ranges, otherwise the number of lines to the nearest one; with `LINE_TOLERANCE = 0` every candidate is at distance 0), then attributed pairs (by the rules under **Attributed** below) before unattributed ones, then by ground-truth `id`, then by the prediction's position after sorting predictions by file, start line, end line, asset type and algorithm. Pairs are taken in that order whenever both sides are still free, so a prediction takes at most one asset and an asset at most one prediction, whatever anchors they share: a tool that reports both the `getInstance` and the `generateKeyPair` of one key generation scores one TP and one duplicate, and a prediction on a `new SecureRandom()` that anchors two draws matches one of them. The attributed tie-break decides which of several candidates on the same lines is matched, so a tool that reports a generic and a specific name for one call (`AES` and `AES-GCM`) is matched on the name that attributes, and two findings on a call with two ground-truth assets pair the way that attributes both. It never makes a pair that is not a candidate, and it does not change TP, FP, FN or duplicates, only which pairs are attributed. A prediction left over that was a candidate for some ground-truth asset is a **duplicate**: every asset it could match was already taken. Duplicates are reported separately and count as neither TP nor FP.

**Scope.** For `scope.kind: files`, predictions in files outside `scope.files` are ignored and reported only as a count. For `scope.kind: pool`, predictions outside the entry's language source files or in excluded paths ([Suite C](#pool-scope)) are dropped before matching and reported only as a count, and recall is labeled "relative to pool", in every row that includes such an entry.

**Detected.** TP is the number of matched pairs. FP is the number of unmatched predictions in scope that are not duplicates. FN is the number of unmatched ground-truth assets.

**Attributed.** Ground-truth `algorithm` is the specific algorithm without the parameters that have their own fields: `SHA-256`, `SHA-512`, `MD5`, `AES`, `ChaCha20-Poly1305`, `RSA`, `RSA-OAEP`, `ECDSA`, `Ed25519`, `HMAC`, `PBKDF2`, `ML-KEM-768`. It is never a family such as `SHA-2`. The digest a signature or MAC computes is the `hash` parameter, not part of the name.

Before comparing, both the ground truth and the prediction are canonicalized by the same function, `algo.Canonicalize`. The tables in `internal/algo/algo.go` (algorithm names and aliases, digests, block ciphers and their key sizes, EC schemes, RSA schemes, the schemes that a digest splits off, JCA signature names, JWS and JWA names, modes, paddings, curves) are the normative lists; adding to them is a change to these rules.

1. A name's key is the name uppercased with `-`, `_` and spaces removed. A name whose key is in the algorithm table becomes the table's spelling, so `SHA256`, `SHA-256` and `sha_256` are `SHA-256`, and `3DES`, `DESede` and `TripleDES` are `3DES`. `Curve25519` and `X25519` are different algorithms.
2. A block cipher (AES, ARIA, Camellia, SM4, DES, 3DES, Blowfish, Twofish, SEED) followed by a key size, a mode, or a key size and then a mode, splits into the cipher, `key_size` and `mode`. A mode may be followed by a padding from the padding table (rule 9), which splits into `padding`. Because the key drops separators, the key size may be glued to the cipher, as in the names sonar-cryptography and CBOMkit write. The key size must be one the cipher has: 128, 192 or 256 for AES, ARIA, Camellia and Twofish; 128 for SM4 and SEED; 56 or 64 for DES; 112, 128, 168 or 192 for 3DES (effective sizes and sizes with parity bits); a multiple of 8 from 32 to 448 for Blowfish. Any other number keeps the name whole. The modes are ECB, CBC, CFB, OFB, CTR, GCM, CCM, XTS, SIV, GCM-SIV, OCB, KW and KWP. A CFB or OFB followed by a feedback size of 1, 8, 16, 32, 64 or 128 bits (`CFB8`, `OFB128`) is the base mode, and the size is dropped. `AES-256-GCM` and `AES256-GCM` are `AES` with `key_size` 256 and `mode` GCM; `AES-GCM` is `AES` with `mode` GCM; `AES-CFB8` is `AES` with `mode` CFB; `AES128-CBC-PKCS5` and `AES-128-CBC-PKCS5` are `AES` with `key_size` 128, `mode` CBC and `padding` PKCS7. `AES-512` stays whole, and so does `AES128-PKCS5`, a padding with no mode.
3. A Java (JCA) transformation `ALG/MODE/PADDING`, a name with at least two `/`, splits at the first two into the algorithm, `mode` and `padding`. The algorithm part is canonicalized by these rules, so `AES_256/GCM/NoPadding` is `AES` with `key_size` 256, `mode` GCM and `padding` none. The mode part goes through the mode table, and a mode the table does not list (`NONE`) is reduced to its key. The padding part may hold a slash itself (`OAEPWithSHA-512/256AndMGF1Padding`). A name in the algorithm table is never split, so `SHA-512/256` stays whole, and a name with one `/` is not a transformation.
4. An EC scheme (EC, ECDSA, ECDH, ECIES) followed by a curve from the curve table splits into the scheme and `curve`. Curves are canonicalized wherever they appear: `secp256r1` and `prime256v1` are `P-256`, `secp384r1` is `P-384`, `secp521r1` is `P-521`; `secp256k1` and the brainpool curves keep their names.
5. An RSA scheme name is `RSA` with the padding it names: `RSA-OAEP` and `RSAES-OAEP` are `RSA` with `padding` OAEP; `RSA-PSS` and `RSASSA-PSS` are `RSA` with `padding` PSS; `RSA-PKCS1`, `RSA-PKCS1v15`, `RSASSA-PKCS1-v1_5` and `RSAES-PKCS1-v1_5` are `RSA` with `padding` PKCS1v15. `RSA` or any of these followed by a positive integer also splits off `key_size`: `RSA-2048` is `RSA` with `key_size` 2048, and `RSA-OAEP-3072` is `RSA` with `padding` OAEP and `key_size` 3072. A digest after a signature scheme or after RSA-OAEP splits by rule 6 (`RSA-PSS-SHA256`, `RSA-OAEP-SHA256`). The JWA names `RSA-OAEP-256`, `RSA-OAEP-384` and `RSA-OAEP-512` name a digest, not a key size (rule 11). Anything else after the scheme keeps the name whole (`RSA-KEM`).
6. A signature, MAC, RSA-OAEP or PBKDF2 scheme followed by a digest splits into the scheme's algorithm, the padding the scheme names and `hash`. The digests are the hashes in the algorithm table: MD4, MD5, SHA-1, SHA-224, SHA-256, SHA-384, SHA-512, SHA-512/224, SHA-512/256, the four SHA3 sizes, RIPEMD-160, BLAKE2b, BLAKE2s, BLAKE3 and SM3. The schemes are `HMAC`, `ECDSA`, `DSA` and `RSA` with no padding, `RSA-PSS` and `RSASSA-PSS` with padding PSS, `RSA-PKCS1`, `RSA-PKCS1v15`, `RSASSA-PKCS1` and `RSASSA-PKCS1-v1_5` with padding PKCS1v15, `RSA-OAEP` and `RSAES-OAEP` with padding OAEP, and `PBKDF2`, `PBKDF2-HMAC` and the JCA `PBKDF2WithHmac` with no padding. `HMAC-SHA-256` and `HmacSHA256` are `HMAC` with `hash` SHA-256; `ECDSA-SHA256` is `ECDSA` with `hash` SHA-256; `RSASSA-PKCS1-SHA-256` is `RSA` with `padding` PKCS1v15 and `hash` SHA-256; `RSA-OAEP-SHA-256` is `RSA` with `padding` OAEP and `hash` SHA-256; `PBKDF2-SHA256`, `PBKDF2-HMAC-SHA256` and `PBKDF2WithHmacSHA256` are `PBKDF2` with `hash` SHA-256. `PBKDF2-HMAC` and `PBKDF2WithHmac` with no digest are aliases of `PBKDF2`, since HMAC is the PRF PBKDF2 uses. A Java (JCA) signature name `<digest>with<signature>` splits the same way: `SHA256withRSA` is `RSA` with `padding` PKCS1v15, which is what JCA's plain RSA signature is, and `hash` SHA-256; `SHA256withRSA/PSS` and `SHA256withRSAandMGF1` have padding PSS; `SHA384withECDSA` and `SHA1withDSA` have none. Anything else keeps the name whole: `HMACSHA2` (no digest size), `Ed25519-SHA512` and `SHA256withEd25519` (Ed25519 is not a scheme here) and `HKDF-SHA256` (HKDF is not a scheme here). A bare `HMAC` has no hash, so it does not attribute against a ground truth that sets one. The ground truth sets no `hash` on RSA-OAEP or PBKDF2 ([annotation guide](docs/annotation-guide.md#fields)), so a prediction's split-off digest there is a parameter the ground truth does not set.
7. Any other name is reduced to its key and kept whole: `SHA-256` does not split. In sonar-cryptography's names, `HMACSHA2` (no digest size), `MGF1`, `RAW` and `ConcatenationKDF` stay whole this way.
8. A name containing `$` (`$ALG`, `SHA-$bits`) is an unresolved placeholder and counts as no algorithm.
9. Paddings are canonicalized by the padding table, in the name and in the `padding` field: `NoPadding` is `none`; `PKCS5Padding`, `PKCS7Padding` and the CycloneDX `pkcs5` and `pkcs7` are `PKCS7`; `PKCS1Padding` and the CycloneDX `pkcs1v15` are `PKCS1v15`; `OAEPPadding`, `OAEPWith<digest>AndMGF1Padding` for each JCA OAEP digest, and the CycloneDX `oaep` are `OAEP`, which drops the digest; `PSSPadding` and the CycloneDX `pss` are `PSS`. Any other padding is reduced to its key.
10. Explicit `mode` and `curve` fields are canonicalized by the mode and curve tables, an explicit `hash` by the algorithm table (`SHA256` is `SHA-256`), and `key_size` is a number. A parameter split from the name fills its field only when the field is empty. When both are set and disagree, the explicit field wins and the score report lists the disagreement (`name_conflicts` in the JSON report).
11. A JWS or JWA algorithm name is what its table entry computes: `HS256`, `HS384` and `HS512` are `HMAC` with that `hash`; `RS256` to `RS512` are `RSA` with `padding` PKCS1v15 and that `hash`; `PS256` to `PS512` are `RSA` with `padding` PSS and that `hash`; `ES256`, `ES384` and `ES512` are `ECDSA` with `curve` P-256, P-384 and P-521 and `hash` SHA-256, SHA-384 and SHA-512; `ES256K` is `ECDSA` with `curve` secp256k1 and `hash` SHA-256; `RSA-OAEP-256`, `RSA-OAEP-384` and `RSA-OAEP-512` are `RSA` with `padding` OAEP and that `hash`. The name may follow the algorithm it computes, so `RSA-RS256` (crypto-finder's name for python-jose's RS256) is `RS256` and `ECDSA-ES256` is `ES256`; with any other prefix the name stays whole (`HMAC-RS256`). `EdDSA` names no curve, so it is an algorithm of its own in the algorithm table and equals neither `Ed25519` nor `Ed448`.

A matched pair is attributed when, after canonicalization, the ground truth's algorithm, if it has one, equals the prediction's, every parameter the ground truth has (`mode`, `padding`, `key_size`, `curve`, `hash`, including those split from its name) is present in the prediction and equal, and, when the ground truth sets `material_type`, the prediction's `material_type` is the same. `material_type` is a CycloneDX 1.7 `relatedCryptoMaterialProperties.type` and is compared as is. A prediction may carry parameters the ground truth does not set.

**Reachability.** Over matched pairs whose ground-truth `reachable` is not `unknown`, in entries whose predictions report reachability, a confusion matrix of ground-truth reachable (rows) by predicted reachable (columns). A predicted `unknown` is the "no answer" column. The matrix is reported overall and by ground-truth depth (0, 1, 2+). When no scored entry's predictions report reachability, reachability is n/a, never zero.

**Suite B pair discrimination.** For each pair, the tool discriminates correctly when every ground-truth asset of the reachable variant annotated `reachable: true` is matched with predicted `true`, and no ground-truth asset of the unreachable variant annotated `reachable: false` is matched with predicted `true`. Assets annotated otherwise in a variant, such as application crypto that is reachable in both, do not decide the pair. A pair is skipped, with the reason, when either variant has no ground truth or no prediction file, when either variant's predictions do not report reachability, or when a variant has no asset of the kind above. The score is correct pairs over scored pairs.

**Suite B reachability.** A view of its own over the suite B pair entries (`suite_b` in the JSON report), broken down by language, by scenario and by both. Unlike the confusion matrix above, it counts every ground-truth asset of those entries, matched or not: the outcome of an asset is the matched prediction's answer (`reachable`, `unreachable` or no answer), or `not detected` when no prediction matched it.

- Reachable precision = reachable assets answered reachable / all assets answered reachable.
- Reachable recall = reachable assets answered reachable / all reachable assets. A not-detected asset and no answer both count as misses, so a tool cannot raise its recall by detecting less.
- False reachable = `reachable: false` assets of unreachable variants answered reachable / those assets detected. It is the rate at which a tool calls crypto reachable when the application has no call path to it.
- Depth accuracy = matched assets whose answered depth (0, 1, 2+) equals the ground truth's / matched assets answered `reachable` or `unreachable` with a depth. An answer without a depth is counted apart (`depth_missing`). Distance accuracy compares the exact dependency distance (`distance`, 3 for app -> A -> B -> C) over the matched assets whose prediction states one.
- Pairs: the pair discrimination above, grouped by the reachable variant's language and scenario.

A tool whose suite B predictions report no reachability is shown as having none. Its outcome table only shows what it detected, and no reachability metric is printed for it, never a zero.

`scope.components`, when the ground truth sets it, lists the dependency components the annotation covers. A prediction in any other dependency component is ignored like one outside `scope.files`. Project code stays in scope.

**Entries.** An entry with ground truth but no prediction file is reported as "not run", not as all FN. An entry with no ground truth is skipped with a note.

### Object-level view

The operation-level rules above are the primary view. The object-level view is computed from the same match, with the same constants, and is reported after it (`object_level` in the JSON report).

- **Object.** A ground-truth object is the set of an entry's assets that share an `object` id, or a single asset with no `object`. Object ids are compared within one entry only. All the assets of an object have the same `asset_type`, which `cbench validate` checks.
- **Detected.** An object is detected when any of its assets is in a matched pair under the candidate-match and assignment rules above. TP is the number of detected objects, and FN the number of objects none of whose assets is matched.
- **Predictions.** For each detected object, one of the predictions matched to its assets counts toward TP, and every other prediction matched to it is a duplicate. An operation-level duplicate is a duplicate here too, because every asset it was a candidate for is matched, so its object is detected. FP is the operation-level FP: the unmatched in-scope predictions that are not duplicates. Duplicates count as neither TP nor FP.
- **Attributed.** An object is attributed when at least one of its matched assets is attributed under the rules above.
- **Breakdowns.** Precision, recall, F1 and attribution are reported overall, by language, by asset type and by entry (one entry per library in suite A), with the formulas in [Metrics](#metrics). An object is broken down by its asset type, an FP or duplicate by the prediction's. Rows that include a `pool` entry are labeled as in the operation-level view.

An example: an RSA key generated on one line and used to encrypt and decrypt on two later lines is one object with three assets. A tool that reports only the key generation scores TP 1 and FN 2 at operation level, and TP 1 and FN 0 at object level. A tool that reports all three scores TP 3 at operation level and, at object level, TP 1 with two duplicates.

## Metrics

Detection, for each row of the breakdowns (overall, by suite, by language, by asset type, language × asset type, and by entry):

- precision = TP / (TP + FP);
- recall = TP / (TP + FN);
- F1 = 2·TP / (2·TP + FP + FN), which equals the harmonic mean of precision and recall wherever both are defined;
- TP, FP, FN and duplicates as counts.

A predicted asset is broken down by the entry's suite and language and by its own `asset_type`; a matched pair and an FN by the ground truth's. Any ratio whose denominator is 0 is printed `n/a`.

Attribution: attributed TP / TP, attributed precision = attributed TP / (TP + FP), and attributed recall = attributed TP / (TP + FN). A detected but unattributed pair counts against both.

Reachability: the confusion matrices above, with reachable precision (pairs answered `true` that are reachable, over pairs answered `true`) and reachable recall (reachable pairs answered `true`, over reachable pairs; no answer counts as a miss).

Suite B: correct pairs over scored pairs.

Object level: the detection and attribution formulas above, over objects as defined in [Object-level view](#object-level-view), overall, by language, by asset type and by entry.

## Targets

Pre-registered on 2026-11-05, before any tool is tuned to them: **precision >= 0.90 and recall >= 0.85**, for each tool, in every language × asset type cell of suite A (`algorithm`, `certificate`, `protocol`, `related-crypto-material`), in each language over all asset types, and in each asset type over all languages. The object-level view is the headline; the operation-level view is reported next to it against the same targets.

- A cell passes when both precision and recall meet their target. A ratio whose denominator is 0 counts as met (a cell with no predictions cannot miss precision, one with no ground truth cannot miss recall), and a cell with neither ground truth nor predictions is `n/a`, not a pass.
- The comparison is exact on the counts: precision meets its target when 10·TP >= 9·(TP + FP), recall when 100·TP >= 85·(TP + FN). Printed ratios are rounded to three decimals and do not decide a cell.
- `go run ./scripts/scoreboard` prints the target tables, one per tool and view, and [results/README.md](results/README.md#targets) holds them.

## Hold-out policy

The public repository holds only the `dev` split. The `holdout` split lives in a private overlay with the same layout, passed with `--overlay`, and no tool configuration is tuned against it. To be written in full.

## Versions and contributions

A version of the benchmark is its corpus, its ground truth and these rules. Every published result names the version it scores. Anyone may contribute cases and corrections, and accepted contributions join the existing suites in the next version. They never change a published version.

**Version 1** is the benchmark as first published: the suite A list frozen on 2026-11-04, the 45 suite B pairs, and the ten suite C repositories selected on 2026-11-13, with the results of 2026-11-12 and 2026-11-13. Version 1 stays reproducible exactly: once the first accepted contribution merges, the commit before it is tagged `v1`, and every later version gets a tag of its own when it is released.

**Between versions.** Accepted contributions merge into `main` as they are accepted. The results pages on `main` keep scoring the last released version until the next one is released. An entry that has no prediction file is reported as not run, never as missed, so re-scoring a published run on `main` does not change its counts. A ground-truth correction to an existing entry does change them; that is why each version is reproduced from its own tag.

**Releasing a version.** A release has a date. On that date the corpus and ground truth are frozen, every tool is run again on the whole corpus at the versions recorded in its run record, and the results are published under the new version. The results of earlier versions stay published next to them. Any rule change a release needs goes into the [change log](#change-log) like every other rule change, applied to every tool alike.

**What can be contributed:**

| Contribution | Joins | How |
|---|---|---|
| A suite A program for a library on the [list](#suite-a-library-list) | That library's entry, as a new program directory | Fixture, ground truth, as below |
| A suite A program for a library not on the list | Suite A, as a new entry | The library is recorded in `corpus/libraries.yaml` as contributed, apart from the ranked rows, so it never displaces a library the [rule](#suite-a-library-list) ranked |
| A suite B scenario, or an existing scenario in another language or framework | Suite B, as a new pair | The pair rule of [fixtures/README-suite-b.md](fixtures/README-suite-b.md): the two variants share their libraries and differ in one change |
| A ground-truth error or a missed asset, in any suite | The next version's ground truth | An issue that names the entry, file, lines and the guide rule it breaks |
| A gap or ambiguity in the [annotation guide](docs/annotation-guide.md) | The guide, as a dated sentence | An issue or a pull request against the guide |

Suite C repositories are not contributed. They come only from the pre-registered [selection rule](#suite-c-selection), applied again on a new date for a new version, so no one can pick a repository after seeing how a tool does on it. A proposed change to the rule is decided and dated before that selection runs.

**Ground truth of a contribution.** The contributor's annotation is the first of the [two annotations](#ground-truth-process). The maintainers run the second, independent one and adjudicate every disagreement against the guide, as for any entry, and [docs/annotation-log.md](docs/annotation-log.md) records the agreement counts, the contributor, and whether each annotator was a person or an agent.

**Blind acceptance.** A contribution is accepted or rejected on whether its programs build and run with pinned dependencies and whether its ground truth follows the guide. No tool is run on a contributed case before its ground truth is final, and no case is accepted, changed or rejected because of what a tool, crypto-finder included, finds on it. A case that every tool misses is as welcome as any other. Proposals and their outcomes stay public in the repository's issues and pull requests.

## Competitor configuration

The exact version, command line and configuration of every competing tool, chosen to give each tool its best fair run. Each run records its exact commands next to its output.

**crypto-finder.** `crypto-finder scan --ruleset-version VERSION --include-tests --export-callgraph-project-reachability --export-callgraph CALLGRAPH --output INTERIM DIR`, adapted with `cbench adapt crypto-finder`. Java entries run with a Java 21 runtime on the path. The suite A and B runs use v0.54.0, the first release that downloads the ruleset from `/v3/cryptography/rulesets` as a bundle with a signed lease and keeps it encrypted in its cache; its report records the ruleset checksum as the lease's payload hash, the same for every API key, so the checksum still identifies the rules. `--include-tests` makes crypto-finder scan test sources, which its default leaves out; the benchmark scores every file, and the other tools are configured the same way (sonar-cryptography's `CBOMKIT_EXCLUDE` below). The flag joined this configuration on 2026-11-13, after the first suite C score showed the default skipping test paths; suites A and B have no test files, so their scores do not change, and the suite C first score stays the frozen default run ([change log](#change-log)).

**cdxgen 13.6.0** (`scripts/run-cdxgen.sh ENTRY_DIR OUT`). A Go entry runs `cdxgen -t go -o sbom.json DIR` and then `evinse -i sbom.json -o OUT -l go DIR`, which runs cdxgen's golem analyzer. A Rust entry runs the same with `-t rust` and `-l rust` (rusi). Any other entry runs `cbom -o OUT DIR`, whose source analysis covers JavaScript and TypeScript; for Java and Python, cdxgen 13.6.0 inventories crypto libraries, keystores and certificates but not algorithm use in source. The output goes through `cbench adapt cbom --cdxgen --source-root DIR`. Golem runs on its default package pattern, `./...`. `--golem-patterns all` also analyzes dependency modules, but golem then keeps one location per algorithm across the whole build, so the project's own uses disappear when a dependency uses the same algorithm, and on the Go pair it scored lower (F1 0.286 against 0.667).

**sonar-cryptography 1.7.0** (`scripts/run-sonar-cryptography.sh ENTRY_DIR OUT`). The plugin runs headless in the CBOMkit-action v2.3.0 container (`ghcr.io/cbomkit/cbomkit-action`, pinned by digest), which embeds sonar-cryptography-plugin 1.7.0 through cbomkit-lib 1.3.0 and drives its detection rules through the SonarQube Java (8.22), Python (5.29) and Go frontends, with no SonarQube server, account or token. The 1.7.0 release publishes no plugin jar, so a SonarQube server would need the plugin built from source; the container is both lighter and the published build. The script checks the three embedded versions and refuses any other. It scans a copy of the entry with no network, one language per entry (go.mod is Go, a Maven or Gradle build file is Java, anything else Python), and three settings that matter:

1. The JVM runs inside the workspace, since occurrence locations are written relative to its working directory; elsewhere they carry the mount path.
2. A Python entry without `pyproject.toml`, `setup.cfg` or `setup.py` gets an empty `setup.cfg` in the copy. Without a build file at the root, cbomkit-lib scans only the first leaf directory it finds and silently drops the rest.
3. `CBOMKIT_EXCLUDE` matches nothing, because the default excludes test files and the benchmark scores every file.

A Java entry must be built before the scan, with its dependency jars inside the entry (`mvn package dependency:copy-dependencies`); the scanner resolves types from the `.class` files and jars under the entry, and the script refuses a Java entry without `.class` files. The CBOM is CycloneDX 1.6 with `evidence.occurrences`, which `cbench adapt cbom` reads without flags. The plugin analyzes the scanned source only: it has no dependency analysis and no reachability.

**CodeQL** quantum queries are not adapted yet. They emit SARIF results, and DGML graphs, not CBOM, so an adapter would:

1. pin the CodeQL CLI and query pack versions and build one database per language per entry;
2. read SARIF `results[].locations[].physicalLocation` (`artifactLocation.uri` relative to the source root, `region.startLine` and `endLine`) as file and lines;
3. map each query's `ruleId` and result message to `asset_type`, primitive and algorithm through a table kept in the adapter, since SARIF has no crypto vocabulary;
4. take no reachability and no dependency origin, since the queries analyze project source only, unless a dataflow query from entry points is added and documented as such;
5. ignore the DGML graphs, which describe data flow for display rather than assets.

## Reproducibility

Every result records the versions of every tool that produced it. crypto-finder results also record the ruleset version and checksum, and every crypto-finder run pins the ruleset with `--ruleset-version`. Corpus repositories are fetched at the exact commit in `corpus/manifest.yaml`.

## Change log

Every change applied to every tool, and every tool was scored again from its stored predictions. [results/README.md](results/README.md#how-the-scoring-changed) has the effect on the scores.

| Date | Change | Why |
|---|---|---|
| 2026-11-04 | A digest splits off signature and MAC names into a `hash` parameter (rule 6). Related crypto material that CycloneDX names (IVs, nonces, salts, tags, shared secrets, seeds) becomes annotated assets with a `material_type` ([annotation guide](docs/annotation-guide.md#related-crypto-material)). | Made after the Python pilot results were published; the pilot pages showed the scores before and after. |
| 2026-11-04 | The [object-level view](#object-level-view) is added and ground-truth assets gain an optional `object` field. Rule 6 also splits a digest off RSA-OAEP and PBKDF2 names, `PBKDF2-HMAC` becomes an alias of `PBKDF2`, and rule 11 adds JWS and JWA names. | Some tools, such as sonar-cryptography, report a crypto object once, where it is created; without the second view they lose recall for their granularity rather than for crypto they miss. The Python pilot showed names the rules did not recognize (`RSA-OAEP-SHA-256`, `PBKDF2-HMAC`, `PBKDF2-SHA256`, `RSA-RS256`). The operation level stays the primary view. |
| 2026-11-04 | Strict matching: `LINE_TOLERANCE` goes from 2 to 0, so ranges must overlap, and among candidates at the same distance an attributed pair is taken first. | The old tolerance paired 111 predictions with an asset 1 or 2 lines away, and none was the same operation on a neighbouring line: 57 were the call that names the algorithm before the call that performs it, 9 an IV, nonce or salt reported where it is passed on rather than drawn, and 45 another call nearby. No ground-truth range cut a multi-line expression short. [docs/strict-matching.md](docs/strict-matching.md) lists all 111. |
| 2026-11-05 | An `algorithm` asset may carry `anchors`, the call that names its algorithm for the same object in the same function; a prediction on the range or any anchor is a candidate. The allowed anchors are listed in the [annotation guide](docs/annotation-guide.md#anchors). Fernet's `decrypt` becomes its own operation. | Strict matching broke 57 pairs whose finding sat on the naming call (`KeyPairGenerator.getInstance` before `generateKeyPair`, `jwt.NewWithClaims` before `SignedString`). A tool that reports an object where its algorithm is named is not reporting the wrong line, and the anchors accept that call without accepting unrelated neighbours. 75 assets in 14 entries gained anchors; 49 of the 57 pairs match again. |
| 2026-11-05 | Suite B lands: the suite B reachability view, the `distance` field and `scope.components`. Later the same day, the handler and callback scenarios add 10 pairs and 20 assets; no existing fixture or ground truth changed. | The fixture author had seen crypto-finder's output on early Go and Python fixtures; no fixture was changed to fit a result after that, and every miss is published. |
| 2026-11-08 | A key generation that returns a private key, alone or in a key pair, also creates related crypto material of type `private-key` on the same lines. The value a digest, MAC or signature computes is restated as not material. | CycloneDX 1.7 models a private key as related crypto material, and an inventory is expected to list the private keys a program generates. 150 suite A assets added; suite B has no key generation. No matching rule changed. |
| 2026-11-13 | Suite C: the [selection rule](#suite-c-selection), the [crypto signal](#crypto-signal), what the [`files`](#files-scope) and [`pool`](#pool-scope) scopes commit to, and the [first score freeze](#first-score-freeze), written before any candidate was retrieved (commit `361edb8`). Then the ten repositories were selected by it and added to the manifest with no ground truth. Three clarifications were written after retrieval, and none changes an outcome: counting size-rejected candidates from the git tree, adjudicating the grep pool in full, and the `<id>-pool` entry. `cbench validate` checks `corpus/suite-c.yaml` against the manifest. | Suite C tests whether the suite A scores hold on code no tool was tuned on, so the selection, the scopes and the freeze had to be fixed before anyone sees a suite C result. No scoring rule for suites A and B changed. |
| 2026-11-13 | Suite C `files` ground truth: the 142 sampled files of the ten entries, 214 assets, from two independent annotations adjudicated against the [annotation guide](docs/annotation-guide.md) ([annotation log](docs/annotation-log.md#suite-c-files-scope-2026-11-13)). The guide gained sentences on project helpers and a project's own algorithm implementations, random draws versus identifier libraries, TLS sessions, certificates and keys loaded into a TLS context, crypto run through a command line, non-security uses, where a key generation's primitive is looked for, objects across files, overridden algorithm literals, and suite C reachability fields. | Made before any tool output on suite C was seen: no tool had run on a suite C repository, so neither the annotations nor the guide clarifications could follow a result. No scoring rule changed, and no suite A or B ground truth changed. |
| 2026-11-13 | Suite C `pool` preparation. The scorer drops a `pool` entry's predictions outside the entry's language source files or in excluded paths before matching, by the same rule as `cbench frame` (`frame.InScope`), and reports their number, as the [decisions](#suite-c-decisions) had pre-registered. The ten `<id>-pool` entries join the manifest with no ground truth yet. The [pool](#pool-scope) also takes in the findings of the later crypto-finder run with `--include-tests`. | Made before any pool item was adjudicated and before any pool result existed. The pool is a union, so adding a source only enlarges it, and no first score changes. No scoring rule for suites A and B, and no `files` score, changed: the drop applies only to `pool` entries. |
| 2026-11-13 | Suite C `pool` ground truth: every one of the 10,655 pool items of the ten `<id>-pool` entries adjudicated, 993 assets, from two independent annotations adjudicated against the [annotation guide](docs/annotation-guide.md) ([annotation log](docs/annotation-log.md#suite-c-pool-scope-2026-11-13)), with the verdict of every item in `groundtruth/C/<id>-pool.verdicts.tsv`. The guide gained sentences on a project implementation's internal calls and helpers with a fallback, library facades whose algorithm is checked in the pinned package source, OS data-protection calls, certificate chain verification, key literals, TLS sessions opened by a client over a socket, salts of a plain hash, and assets no pool item covers. | Made before any pool score was computed: the annotators saw the items with no tool or source attribution, and no tool output was read during adjudication. No scoring rule changed, and no suite A, B or `files` ground truth changed. |
| 2026-11-13 | crypto-finder's configuration adds `--include-tests`, so it scans test sources like the other tools ([Competitor configuration](#competitor-configuration)). | The first suite C score showed the default leaving out test paths (90 of 106 `files` FN, 436 of 549 pool FN), while the competitors were configured not to skip tests. Every crypto-finder run from now on uses it. Suites A and B have no test files. The suite C first score is not replaced: it stays the frozen default run, and the `--include-tests` run beside it is the later run. |
| 2026-11-17 | [Versions and contributions](#versions-and-contributions): anyone may contribute suite A programs, suite B pairs, ground-truth corrections and guide clarifications. Accepted contributions join the existing suites in the next version, whose release re-runs every tool on the whole corpus; version 1 is tagged `v1` before the first one merges. A contributor's annotation is the first of the two, and no tool runs on a contributed case before its ground truth is final. Suite C repositories still come only from the selection rule. | The benchmark is published by the maker of one of the tools it compares. Outside cases, accepted blind, make it depend less on the publisher. No scoring rule changed, and no version 1 ground truth or result changed. |
| 2026-11-17 | crypto-finder v0.54.0 replaces v0.53.1 for suites A and B, with ruleset v1.48.0, the latest release on that date. The adapter accepts interim format 1.9 and its `rules.lease`, which it leaves out of the prediction. | v0.54.0 changes only how the ruleset is downloaded. Run on every suite A, B and suite C `files` entry, it gave the same predictions as v0.53.1, asset for asset, so no score changed and the suite C pool gained no item. The suite C first score stays the frozen v0.53.1 run. |
| 2026-12-21 | [Suite E](#suite-e): the tracks, arms, inventory, runs, answer-key rule, scoring rules and freeze, with the prompts and entries in `corpus/suite-e.yaml` and the price table in `corpus/suite-e-pricing.yaml`. `groundtruth/E/` adds verdict labels to existing suite C pool assets: `safe`, `unsafe` or `unclear` for each MD5 and SHA-1 use, and `flagged`, `allowed` or `undetermined` where a public-key asset states no key size or curve. The [annotation guide](docs/annotation-guide.md#suite-e-labels) gained a section for them. | Written before any agent ran on a suite E entry; the harness was tried on a suite A fixture only. Suite E scores agents, not tools, so no tool's score changes: no matching rule for suites A, B and C changed, and no existing ground-truth asset changed. |
| 2026-12-21 | Suite E harness, after the freeze and before any score: `cbench agent-run` makes its corpus, deps and inventory directories absolute, and stops a run set when an agent starts without its inventory tool instead of recording the run. No rule, prompt, entry or price changed. The 14 runs made before the fix were discarded without being scored, and every run of the first score was made after it. | The first run set was started with a relative inventory directory. The tool starts in the agent's work directory, so it did not find the inventory, and arms B and C ran without it while their runs were recorded as `ok`. |
| 2026-12-21 | Suite E, `deps` track, after the first score: a claim that names its component in another way than the ground truth stays in scope and can match when the claimed path has a directory in it and only one component of the ground truth holds an asset at that path. The first score is kept as `score-first.md` in the run set, and the run set was scored again from its stored answers. | The first score ignored 21 claims of arm A in the Python entries that gave the right file and named the component by its import name (`libb`), where the ground truth has the distribution's name (`cbench-deadfn-libb`). Arms B and C copy the package URL from the inventory, so the rule compared how the arms spell a name and not what they found. The change raises the score of the arm without the inventory. It was written after the scores were seen, and its first version had no condition on the directory: that version also pulled claims on the `index.js` of third-party packages into scope, and was narrowed before it was committed. |
| 2026-12-21 | Suite E, a fact about the harness found in the first run set, with no change to a rule: the setting that keeps the file tools inside the work directory also refuses the shell commands it cannot check. | The limits said the shell of arms A and C was not confined on the host of the first score. It was: 112 of 146 shell calls of arm A and 58 of 63 of arm C were refused, and the agent went on with the file tools. The run record lists it as a deviation. |
| 2026-12-21 | Suite E, a second run set with its rules written before it ran: arms A and C again, each agent in a [container](#suite-e-container-run-set) with a free shell and no network but the model provider. No prompt, entry, key or scoring rule changed. The harness was tried on a suite A fixture only. | The host setting that confined the file tools refused most shell commands of arms A and C in the first run set. That held back the baseline the inventory is compared with. |
| 2026-12-21 | Suite E, after both run sets were scored: `scripts/suite-e-location-view.py` counts the answers by file, algorithm and verdict with the lines ignored. No rule and no score changed. | With a free shell the code-only arm scored lower, 0.553 against 0.864 on dependencies. Its answers named the same cryptography and gave wrong lines. The view was written after the scores were seen, so the report uses it to explain them only. The report had said that the inventory decides the dependency question, and that reading was withdrawn. |
| 2026-12-21 | [Suite E real dependencies](#suite-e-real-dependencies): selection, key, question and scoring of a new track, with `cbench dep-key`. No existing rule or score changed. | Written before any candidate was built or measured. The `deps` fixtures did not separate an agent that finds the cryptography from one that is told where it is. |
| 2026-12-21 | Suite E real dependencies: the five entries, selected by the rules of the row above, with their computed keys. No filter changed. | The filters were run three times. In the first two, `cbench dep-key` failed on the standard library of Go 1.27, because the analysis library takes the language version from the `go` command on the `PATH`, which was 1.26. The programs were not at fault, so the whole list was run again from the first candidate with Go 1.27.5 on the `PATH`. The second run had passed prometheus, rclone and open-code-review, which are in the final list too. |
| 2026-12-22 | Suite E real dependencies: two Java and two Python entries added, with their own [rules](#suite-e-real-dependencies-in-java-and-python) and key tools. Go: how the annotators run, and how a claim that names no module is matched. | Requested by the benchmark's owner, because Go alone says nothing about the two languages. Written before a Java or Python candidate was listed and before crypto-finder or an agent ran on an entry. The annotators had started on the Go entries. |
| 2026-12-22 | Suite E real dependencies: the Java and Python entries with their keys and labels, one exception to filter 7 for the second Python entry, and precision by file beside precision by line. | The exception is explained [in place](#suite-e-real-dependencies-in-java-and-python). crypto-finder had run on the Go entries, whose labels were committed before, and nobody had read its findings. No agent had run. |
| 2026-12-22 | Suite E real dependencies: crypto-finder v1.9.0 with ruleset `crypto-cards` v2.0.18 replaces v0.54.0 with v1.48.0. The inventories of v0.54.0 are removed, its 63 runs of arms B and C are discarded, and the 30 runs of arm A stay. | Asked for by the benchmark's owner: v0.54.0 is not the current engine. Written before v1.9.0 scanned an entry and before a run was scored. |
| 2026-12-22 | Suite E real dependencies: crypto-finder `1.9.0+fix.47da32bc.reach.a661562` (v1.9.0 + `crypto-finder` `47da32bc` + `reach` `a661562`) with ruleset `crypto-cards` v2.0.18 replaces unpatched v1.9.0. The four partial v1.9.0 inventories and their 40 arm B/C runs are discarded; the 38 arm A runs stay. | Asked for by the benchmark's owner after investigating three v1.9.0 defects (Go stdlib callback stitch blowup on `go-r-memos`, Gradle `java-platform` missing source JARs on `java-r-halo`, and online HTTP 413 on large requests). Written before any fixed inventory is generated and before any run is scored. |
| 2026-12-22 | Suite E real dependencies: the published crypto-finder v1.9.1 replaces the development build of the row above, and no inventory of that build is used. | A release can be downloaded and checked by a reader, a local build cannot. Written before v1.9.1 scanned an entry and before a run was scored. |
| 2026-12-30 | [Versioned v1 replication](#crypto-finder-v1-replication) of A, B, C and both E run sets with the published v1.11.1 binary and ruleset v2.0.18. Keep the first scores frozen. | The v1 engine changes scanning and dependency analysis. Isolate inventories by version, check their digests and bound resources before comparing the arms. |
| 2026-12-30 | Real dependencies, before the first score. Replace v1.9.1 with the v1.11.1 release on all nine applications. Limit each scanner process tree to 12 GiB and two CPUs and keep failed entries. Freeze the 45 code-only runs. | Previous trial scans put too much pressure on the host. Keep a reproducible ceiling and disclose the change in conditions. |
| 2026-12-30 | Real dependencies, before collection. Add optional `CBENCH_MIN_AVAILABLE_MIB` admission control outside the timed scan. | A cgroup ceiling limits the scanner alone. Other work can leave less free memory than that ceiling. |
| 2026-12-30 | Confirmed the published [v1.11.1](https://github.com/scanoss/crypto-finder/releases/tag/v1.11.1) Linux amd64 archive SHA-256 `1d52a05635a1377e9fc6d4c168d7a05d825611633e9f6eb67933dacfe01b0752` and commit `b786fcbb7b93a1b0bb7ec007da93e2874c9542d9`. The shared-host guard now checks memory pressure too. | The host killed an idle admission probe before the first scanner started. No observation was discarded. |
| 2026-12-30 | Register an exploratory cross-tabulation of exact answers by inventory coverage for the real dependency track. | The first scan produced 277 records, 251 in dependencies. Separate gaps in available evidence from missing answers before collecting B or C and before scoring. The primary metrics are unchanged. |
| 2026-12-30 | Switch the real dependency track to the default hybrid mode before collecting B and C. Publish API, fallback and unanswered counts. | The owner requested production behavior. The four offline projects are capacity evidence only. Reset the local cache and generate every inventory again with one access mode. No agent score was computed. |
| 2026-12-30 | Resolve Go module archive paths below the host against the exact dependency checkout in every real-track arm. | Before B or C and before scoring, all 251 dependency records in the first hybrid inventory had this path form. Verified the paths directly against the source tree. No lines, labels or answers changed. |
| 2026-12-30 | Apply the existing module name normalization to the archive prefix as well, only for unambiguous Go checkouts. | Before collecting B and C, 162 Gitea dependency records had case differences in module names. Verified the exact version and relative file against the prepared sources. A collision, a different version or a case change in the file name is rejected. |
| 2026-12-30 | Before the v1 runs, use the production hybrid service and shared fallback cache for B and its E fixtures. Document terminal failures, host admission, the blind second reviewer and usage stops. | The owner requested the default production mode. Archived scores retain their original modes and versions. |
| 2026-12-30 | Before the v1 agent sessions, save the inventory and timing digests on first launch, verify them on resume and check the full set before publication. | Service responses can change within one release. The new checks reproduce both 2026-12-21 score tables and row files byte for byte. No matching or scoring rule changed. |
| 2026-12-30 | In the v1 suite B report, add an exploratory count of local paths in the terminal progress event, separate from the answer-source counters. | The first Go fixtures completed with skipped local libraries and no API counters. The count was added after those events were seen. No scan, matching rule, score or denominator changes. |
| 2026-12-30 | In the v1 suite B report, distinguish requests rejected for having no direct dependency. | After observing this response on Rust fixtures, add a fixed diagnostic to the resolution table. Keep the registered treatment of every failure and the original scans. |
| 2026-12-30 | Clarify Java preparation and record fallback cache counts and inventory digests in the real-track runner. | The original hybrid runs used separate preparation and scan containers. Future replications now save the same diagnostics automatically. The archived inputs and scoring rules are unchanged. |
| 2026-12-30 | After the first real dependency score, inspect a session with two result events. | The final notification in rclone C/4 had no claims. Keep the 135 original scores and report separately what changes if only its earlier answer is used. This is a post hoc sensitivity check. |
| 2026-12-30 | Add a read-only [transcript audit](scripts/check-agent-results.py) during the v1 series after observing a background notification in a separate run. | Verify that each saved answer corresponds to a single result event. The runner continues to store the final result. This diagnostic never changes inclusion or scoring. |
| 2026-12-30 | After the first v1 host score, add a descriptive [breakdown by inventory coverage](scripts/suite-e-inventory-view.py) for both run sets. | Show where access to code recovered items missing from the inventory. Group exact matches by the existing location overlap field in `items.tsv`. This does not change matching, scores or which sessions count. |
| 2026-12-31 | Register the [dependency follow-up](#real-dependency-follow-up-on-2026-12-31) after seeing the first result and before new sessions or scans. | Separate changes to the agent tool from changes to the scanner. Keep contemporaneous controls and all nine applications. |
| 2026-12-31 | Audit [seven disagreements](results/agents/suite-e-real/2026-12-31-dependency-follow-up/evidence/disagreements/README.md) after the first score. Add an opt-in Go key diagnostic for function literals. | A stored callback can run later than its enclosing initializer. Keep both agent comparisons on the original labels. |
| 2026-12-31 | Register a separate [Go recovery check](#supplemental-check-with-recovered-go-inventories) after inspecting the first repaired Memos inventory and before running any agents on it. | Check whether a local recovery reaches the final answers on both affected applications. No replacement of published data. |
| 2026-12-31 | Specify the [offline addition check](#offline-check-of-additions-to-a-code-only-answer) before computing it. | Measure what an independent code search can retain when a separate pass adds source-backed candidates. Keep the agent outcomes frozen. |
| 2026-12-31 | Trace exact inventory sites to structured tool replies in the [dependency investigation](results/agents/suite-e-real/2026-12-31-dependency-follow-up/evidence/README.md). | Exploratory after reviewing the first transcripts, during collection of the follow-up. Separate the availability of a finding from its appearance in a reply. All scores and inputs stay fixed. |
| 2026-12-31 | Register the [Conductor agent check](#supplemental-check-with-a-recovered-conductor-inventory) after inspecting scanner results and before giving a recovered Java inventory to any agent. | Measure the effect on answers for the application responsible for the largest loss. Use fresh controls and keep the warm input fixed. |
| 2026-12-31 | Register the [warm Go cache check](#warm-go-graph-cache-check) after inspecting the first fallback scans and local file sizes. | Separate the one-time analysis cost from the work left on subsequent scans. No change to agent inputs or scores. |
| 2026-12-31 | Specify a [third-party Go call audit](#third-party-go-call-audit) after examining unsupported additions in the nine-application replay. | Check the effect of a gap in the precision index on all arms using typed call sites. Preserve every frozen score. |
| 2026-12-31 | Specify a separate [check for unresolved dependencies](#review-of-unresolved-dependencies) after inspecting the Go recovery results. | A file in a different dependency can have the same relative path. Measure the effect without rescoring the benchmark in place. |
| 2026-12-31 | Specify a [Gradle version check](#gradle-version-check) after examining Conductor claim failures. | A scan of a whole multi-project build can pin another version from the runtime of the application being evaluated. |
| 2026-12-31 | Specify a separate [version review](#explicit-version-review) after inspecting Conductor claims and Gradle resolution. | Measure how many citations receive credit at a different explicit version of the same dependency. |
| 2026-12-31 | Specify [transitive reachability in the real Go builds](#transitive-reachability-in-the-real-go-builds) before grouping existing results by depth. | Assess evidence for indirect dependencies without using the scanner to define the denominator. |
| 2026-12-31 | Specify [transitive reachability in the real Java and Python builds](#transitive-reachability-in-the-real-java-and-python-builds) before grouping their results by depth. | Cover the other four applications. Their package managers define depth, so the counts stay apart from the Go ones. |
| 2026-12-31 | Report that the converter [dropped the application function](results/agents/suite-e-real/2026-12-31-dependency-follow-up/routes/) from every call chain, and add `agent-inventory --routes`. Found after all the comparisons of the real track. | The agents never had the evidence that this track should measure. Published inventories and scores stay as they are. |
| 2026-12-31 | Register the [transitive evidence track](#transitive-evidence-track) as the main track of suite E, before any session. | Measure the entry function, path and conditions, and include an arm without prepared dependency sources. |
| 2026-12-31 | Amend the [transitive evidence track](#transitive-evidence-track) before any session: exact registry hosts, private held-out keys with a published hash, a separate prompt, interface steps reported apart, and what counts as a condition. | The Go module proxy serves this public repository, so an agent with registry access could have downloaded the key. The earlier prompt forbade the network that two arms need. |
